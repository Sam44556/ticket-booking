package ticket

import (
	"context"
	"database/sql"
	"errors"

	checkinapp "github.com/Sam44556/ticket-booking/backend/internal/application/checkin"
	ticketapp "github.com/Sam44556/ticket-booking/backend/internal/application/ticket"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketRepository struct {
	db *pgxpool.Pool
}

func NewTicketRepository(db *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{db: db}
}

var _ ticketdomain.Repository = (*TicketRepository)(nil)

const ticketTypeColumns = `
	id,
	event_id,
	name,
	type,
	description,
	price,
	quantity_total,
	quantity_sold,
	quantity_reserved,
	max_per_order,
	sales_start_at,
	sales_end_at,
	is_active,
	created_at,
	updated_at
`

// CREATE TICKET TYPE
func (r *TicketRepository) Create(
	ctx context.Context,
	ticket *ticketdomain.TicketType,
) error {
	query := `
		INSERT INTO ticket_types (
			id,
			event_id,
			name,
			type,
			description,
			price,
			quantity_total,
			quantity_sold,
			quantity_reserved,
			max_per_order,
			sales_start_at,
			sales_end_at,
			is_active
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		ticket.ID,
		ticket.EventID,
		ticket.Name,
		ticket.Type,
		sqlNullString(ticket.Description),
		ticket.Price,
		ticket.QuantityTotal,
		ticket.QuantitySold,
		ticket.QuantityReserved,
		ticket.MaxPerOrder,
		ticket.SalesStartsAt,
		ticket.SalesEndsAt,
		ticket.IsActive,
	)

	return err
}

// GET TICKET TYPE BY ID
func (r *TicketRepository) GetByID(
	ctx context.Context,
	id string,
) (*ticketdomain.TicketType, error) {
	query := `
		SELECT ` + ticketTypeColumns + `
		FROM ticket_types
		WHERE id = $1
	`

	var row ticketTypeRow

	err := r.db.QueryRow(ctx, query, id).Scan(
		&row.ID,
		&row.EventID,
		&row.Name,
		&row.Type,
		&row.Description,
		&row.Price,
		&row.QuantityTotal,
		&row.QuantitySold,
		&row.QuantityReserved,
		&row.MaxPerOrder,
		&row.SalesStartsAt,
		&row.SalesEndsAt,
		&row.IsActive,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ticketdomain.ErrTicketTypeNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// GET ALL TICKET TYPES FOR AN EVENT
func (r *TicketRepository) GetByEventID(
	ctx context.Context,
	eventID string,
) ([]*ticketdomain.TicketType, error) {
	query := `
		SELECT ` + ticketTypeColumns + `
		FROM ticket_types
		WHERE event_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tickets := make([]*ticketdomain.TicketType, 0)

	for rows.Next() {
		var row ticketTypeRow

		err := rows.Scan(
			&row.ID,
			&row.EventID,
			&row.Name,
			&row.Type,
			&row.Description,
			&row.Price,
			&row.QuantityTotal,
			&row.QuantitySold,
			&row.QuantityReserved,
			&row.MaxPerOrder,
			&row.SalesStartsAt,
			&row.SalesEndsAt,
			&row.IsActive,
			&row.CreatedAt,
			&row.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		tickets = append(tickets, row.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tickets, nil
}

// UPDATE TICKET TYPE
func (r *TicketRepository) Update(
	ctx context.Context,
	ticket *ticketdomain.TicketType,
) error {
	query := `
		UPDATE ticket_types
		SET
			name = $1,
			type = $2,
			description = $3,
			price = $4,
			quantity_total = $5,
			max_per_order = $6,
			sales_start_at = $7,
			sales_end_at = $8,
			is_active = $9,
			updated_at = NOW()
		WHERE id = $10
	`

	result, err := r.db.Exec(
		ctx,
		query,
		ticket.Name,
		ticket.Type,
		sqlNullString(ticket.Description),
		ticket.Price,
		ticket.QuantityTotal,
		ticket.MaxPerOrder,
		ticket.SalesStartsAt,
		ticket.SalesEndsAt,
		ticket.IsActive,
		ticket.ID,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ticketdomain.ErrTicketTypeNotFound
	}

	return nil
}

// DELETE TICKET TYPE
func (r *TicketRepository) Delete(
	ctx context.Context,
	id string,
) error {
	query := `DELETE FROM ticket_types WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ticketdomain.ErrTicketTypeNotFound
	}

	return nil
}

// Helper function to convert empty strings to NULL for database
func sqlNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}

// GetTicketForCheckIn retrieves an issued ticket by its QR code for check-in
// This queries the tickets table, not ticket_types
func (r *TicketRepository) GetTicketForCheckIn(
	ctx context.Context,
	qrCode string,
) (*checkinapp.TicketForCheckIn, error) {
	query := `
		SELECT 
			t.id,
			e.organizer_id,
			t.status
		FROM tickets t
		INNER JOIN ticket_types tt ON t.ticket_type_id = tt.id
		INNER JOIN events e ON tt.event_id = e.id
		WHERE t.qr_token::text = $1
		   OR UPPER(t.ticket_code) = UPPER($1)
	`

	var result checkinapp.TicketForCheckIn

	err := r.db.QueryRow(ctx, query, qrCode).Scan(
		&result.ID,
		&result.OrganizerID,
		&result.Status,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("ticket not found")
	}

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *TicketRepository) GetIssuedByBookingID(
	ctx context.Context,
	bookingID string,
	userID string,
) ([]ticketapp.IssuedTicket, error) {
	query := `
		SELECT
			t.id,
			t.booking_id,
			t.booking_item_id,
			t.event_id,
			t.ticket_type_id,
			t.qr_token::text,
			t.status,
			t.issued_at
		FROM tickets t
		INNER JOIN bookings b ON b.id = t.booking_id
		WHERE t.booking_id = $1 AND b.customer_user_id = $2
		ORDER BY t.issued_at ASC
	`
	rows, err := r.db.Query(ctx, query, bookingID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tickets := make([]ticketapp.IssuedTicket, 0)
	for rows.Next() {
		var issued ticketapp.IssuedTicket
		if err := rows.Scan(
			&issued.ID,
			&issued.BookingID,
			&issued.BookingItemID,
			&issued.EventID,
			&issued.TicketTypeID,
			&issued.QRCode,
			&issued.Status,
			&issued.IssuedAt,
		); err != nil {
			return nil, err
		}
		tickets = append(tickets, issued)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tickets, nil
}
