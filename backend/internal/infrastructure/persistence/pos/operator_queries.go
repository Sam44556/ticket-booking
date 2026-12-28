package pos

import (
	"context"
	"database/sql"

	checkinapp "github.com/Sam44556/ticket-booking/backend/internal/application/checkin"
	posapp "github.com/Sam44556/ticket-booking/backend/internal/application/pos"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

var _ posapp.OperatorQueryRepository = (*StaffRepository)(nil)
var _ checkinapp.ScannerQueryRepository = (*StaffRepository)(nil)

func (r *StaffRepository) ListEventsByOperator(
	ctx context.Context,
	operatorUserID string,
) ([]*eventdomain.Event, error) {
	return r.listEventsByStaffRole(ctx, operatorUserID, string(posdomain.RolePOSOperator))
}

func (r *StaffRepository) ListEventsByScanner(
	ctx context.Context,
	scannerUserID string,
) ([]*eventdomain.Event, error) {
	return r.listEventsByStaffRole(ctx, scannerUserID, string(posdomain.RoleScanner))
}

func (r *StaffRepository) listEventsByStaffRole(
	ctx context.Context,
	userID string,
	staffRole string,
) ([]*eventdomain.Event, error) {
	query := `
		SELECT DISTINCT
			e.id,
			e.organizer_id,
			e.title,
			e.description,
			e.category,
			e.venue_name,
			e.venue_address,
			e.starts_at,
			e.ends_at,
			e.event_image,
			e.status,
			e.created_at,
			e.updated_at
		FROM events e
		INNER JOIN organizers o ON o.id = e.organizer_id
		INNER JOIN organizer_staff os ON os.organizer_id = o.id
		WHERE os.user_id = $1
		  AND os.staff_role = $2
		  AND o.verification_status = 'approved'
		  AND e.status = 'published'
		ORDER BY e.starts_at ASC
	`

	rows, err := r.db.Query(ctx, query, userID, staffRole)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*eventdomain.Event, 0)
	for rows.Next() {
		var (
			id, organizerID, title, category, venueName, status string
			description, venueAddress, eventImage               sql.NullString
			startsAt, endsAt, createdAt, updatedAt              sql.NullTime
		)
		if err := rows.Scan(
			&id,
			&organizerID,
			&title,
			&description,
			&category,
			&venueName,
			&venueAddress,
			&startsAt,
			&endsAt,
			&eventImage,
			&status,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, &eventdomain.Event{
			ID:           id,
			OrganizerID:  organizerID,
			Title:        title,
			Description:  description.String,
			Category:     eventdomain.Category(category),
			VenueName:    venueName,
			VenueAddress: venueAddress.String,
			StartsAt:     startsAt.Time,
			EndsAt:       endsAt.Time,
			EventImage:   eventImage.String,
			Status:       eventdomain.Status(status),
			CreatedAt:    createdAt.Time,
			UpdatedAt:    updatedAt.Time,
		})
	}
	return events, rows.Err()
}

func (r *StaffRepository) ListSalesByOperator(
	ctx context.Context,
	operatorUserID string,
) ([]posapp.OperatorSale, error) {
	query := `
		SELECT
			b.id,
			b.booking_reference,
			b.event_id,
			COALESCE(e.title, ''),
			b.buyer_name,
			b.total_amount::bigint,
			b.currency,
			COALESCE((
				SELECT CASE WHEN p.payment_method = 'online' THEN 'card' ELSE p.payment_method END
				FROM payments p
				WHERE p.booking_id = b.id
				ORDER BY p.created_at DESC
				LIMIT 1
			), 'cash') AS payment_method,
			b.status,
			b.created_at
		FROM bookings b
		LEFT JOIN events e ON e.id = b.event_id
		WHERE b.sold_by_user_id = $1
		  AND b.sales_channel = 'pos'
		ORDER BY b.created_at DESC
		LIMIT 100
	`

	rows, err := r.db.Query(ctx, query, operatorUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sales := make([]posapp.OperatorSale, 0)
	saleIdxByID := make(map[string]int)
	bookingIDs := make([]string, 0)

	for rows.Next() {
		var sale posapp.OperatorSale
		if err := rows.Scan(
			&sale.ID,
			&sale.BookingReference,
			&sale.EventID,
			&sale.EventTitle,
			&sale.BuyerName,
			&sale.TotalAmount,
			&sale.Currency,
			&sale.PaymentMethod,
			&sale.Status,
			&sale.CreatedAt,
		); err != nil {
			return nil, err
		}
		sale.OperatorID = operatorUserID
		sale.Items = make([]posapp.SaleItemSummary, 0)
		saleIdxByID[sale.ID] = len(sales)
		bookingIDs = append(bookingIDs, sale.ID)
		sales = append(sales, sale)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(bookingIDs) == 0 {
		return sales, nil
	}

	itemRows, err := r.db.Query(ctx, `
		SELECT
			bi.booking_id,
			bi.ticket_type_id,
			COALESCE(tt.name, 'Ticket'),
			bi.quantity,
			bi.unit_price::bigint,
			bi.subtotal::bigint
		FROM booking_items bi
		LEFT JOIN ticket_types tt ON tt.id = bi.ticket_type_id
		WHERE bi.booking_id = ANY($1)
		ORDER BY bi.created_at ASC
	`, bookingIDs)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var (
			bookingID string
			item      posapp.SaleItemSummary
		)
		if err := itemRows.Scan(
			&bookingID,
			&item.TicketTypeID,
			&item.TicketName,
			&item.Quantity,
			&item.UnitPrice,
			&item.Subtotal,
		); err != nil {
			return nil, err
		}
		if idx, ok := saleIdxByID[bookingID]; ok {
			sales[idx].Items = append(sales[idx].Items, item)
		}
	}

	return sales, itemRows.Err()
}
