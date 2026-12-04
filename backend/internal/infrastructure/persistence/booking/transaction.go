package booking

import (
	"context"
	"errors"
	"fmt"

	bookingapp "github.com/Sam44556/ticket-booking/backend/internal/application/booking"
	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingTransaction struct {
	db *pgxpool.Pool
}

func NewBookingTransaction(db *pgxpool.Pool) *BookingTransaction {
	return &BookingTransaction{db: db}
}

var _ bookingapp.BookingTransaction = (*BookingTransaction)(nil)

// CreateWithInventoryReservation performs everything in one transaction:
// 1. Reserve tickets for every booking item
// 2. Save the booking
// 3. Save all booking items
func (r *BookingTransaction) CreateWithInventoryReservation(
	ctx context.Context,
	item *bookingdomain.Booking,
) error {
	if item == nil {
		return errors.New("booking cannot be nil")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Step 1: Reserve the tickets for every booking item.
	for _, bookingItem := range item.Items {
		if bookingItem.Quantity <= 0 {
			return errors.New("booking quantity must be greater than zero")
		}

		result, err := tx.Exec(ctx, `
			UPDATE ticket_types
			SET quantity_reserved = quantity_reserved + $2,
				updated_at = $3
			WHERE id = $1
			  AND is_active = TRUE
			  AND quantity_total - quantity_sold - quantity_reserved >= $2
			  AND (sales_start_at IS NULL OR sales_start_at <= $3)
			  AND (sales_end_at IS NULL OR sales_end_at >= $3)
		`,
			bookingItem.TicketTypeID,
			bookingItem.Quantity,
			item.CreatedAt,
		)

		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return fmt.Errorf(
				"%w: ticket type %s",
				ErrInventoryUnavailable,
				bookingItem.TicketTypeID,
			)
		}
	}

	// Step 2: Save the booking.
	_, err = tx.Exec(ctx, `
		INSERT INTO bookings (
			id,
			booking_reference,
			event_id,
			customer_user_id,
			buyer_name,
			buyer_email,
			buyer_phone,
			sales_channel,
			sold_by_user_id,
			total_amount,
			currency,
			status,
			idempotency_key,
			expires_at,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13, $14, $15, $16
		)
	`,
		item.ID,
		item.BookingReference,
		item.EventID,
		sqlNullString(item.CustomerUserID),
		item.BuyerName,
		sqlNullString(item.BuyerEmail),
		sqlNullString(item.BuyerPhone),
		item.SalesChannel,
		sqlNullString(item.SoldByUserID),
		item.TotalAmount,
		"ETB", // Currency (from migration default)
		item.Status,
		sqlNullString(item.IdempotencyKey),
		item.ExpiresAt,
		item.CreatedAt,
		item.UpdatedAt,
	)
	if err != nil {
		return err
	}

	// Step 3: Save all booking items.
	for _, bookingItem := range item.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO booking_items (
				id,
				booking_id,
				event_id,
				ticket_type_id,
				quantity,
				unit_price,
				subtotal
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`,
			bookingItem.ID,
			item.ID,
			bookingItem.EventID,
			bookingItem.TicketTypeID,
			bookingItem.Quantity,
			bookingItem.UnitPrice,
			bookingItem.Subtotal,
		)

		if err != nil {
			return err
		}
	}

	// Step 4: Commit everything together.
	return tx.Commit(ctx)
}

// CancelAndReleaseInventory cancels a pending booking and releases its reserved tickets.
func (r *BookingTransaction) CancelAndReleaseInventory(
	ctx context.Context,
	item *bookingdomain.Booking,
) error {
	if item == nil {
		return errors.New("booking cannot be nil")
	}

	return r.changeStatusAndReleaseInventory(ctx, item.ID, "cancelled", false)
}

// ExpireAndReleaseInventory expires a pending booking and releases its reserved tickets.
func (r *BookingTransaction) ExpireAndReleaseInventory(
	ctx context.Context,
	item *bookingdomain.Booking,
) error {
	if item == nil {
		return errors.New("booking cannot be nil")
	}

	return r.changeStatusAndReleaseInventory(ctx, item.ID, "expired", true)
}

// changeStatusAndReleaseInventory is shared logic for cancellation and expiration.
func (r *BookingTransaction) changeStatusAndReleaseInventory(
	ctx context.Context,
	bookingID string,
	newStatus string,
	requireExpired bool,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Step 1: Lock the booking.
	var currentStatus string
	var isExpired bool

	err = tx.QueryRow(ctx, `
		SELECT status, (expires_at IS NOT NULL AND expires_at <= NOW())
		FROM bookings
		WHERE id = $1
		FOR UPDATE
	`, bookingID).Scan(&currentStatus, &isExpired)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}

	// Step 2: Prevent releasing inventory more than once.
	if currentStatus != "pending" {
		if currentStatus == newStatus {
			return nil
		}
		return ErrBookingNotPending
	}

	if requireExpired && !isExpired {
		return ErrBookingNotExpired
	}

	// Step 3: Get the ticket quantities belonging to this booking.
	rows, err := tx.Query(ctx, `
		SELECT ticket_type_id, quantity
		FROM booking_items
		WHERE booking_id = $1
	`, bookingID)
	if err != nil {
		return err
	}

	type reservedItem struct {
		TicketTypeID string
		Quantity     int
	}

	var items []reservedItem

	for rows.Next() {
		var bookingItem reservedItem

		if err := rows.Scan(
			&bookingItem.TicketTypeID,
			&bookingItem.Quantity,
		); err != nil {
			rows.Close()
			return err
		}

		items = append(items, bookingItem)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return err
	}

	// Step 4: Release each ticket quantity.
	for _, bookingItem := range items {
		result, err := tx.Exec(ctx, `
			UPDATE ticket_types
			SET quantity_reserved = quantity_reserved - $2,
				updated_at = NOW()
			WHERE id = $1
			  AND quantity_reserved >= $2
		`,
			bookingItem.TicketTypeID,
			bookingItem.Quantity,
		)

		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return fmt.Errorf(
				"cannot release reserved inventory for ticket type %s",
				bookingItem.TicketTypeID,
			)
		}
	}

	// Step 5: Update the booking status.
	_, err = tx.Exec(ctx, `
		UPDATE bookings
		SET status = $2,
			updated_at = NOW()
		WHERE id = $1
	`, bookingID, newStatus)

	if err != nil {
		return err
	}

	// Step 6: Commit both the inventory and booking changes.
	return tx.Commit(ctx)
}
