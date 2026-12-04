package booking

import (
	"context"
	"database/sql"
	"errors"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{
		db: db,
	}
}

// Check that this repository satisfies the domain interface.
var _ bookingdomain.Repository = (*BookingRepository)(nil)

const bookingColumns = `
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
`

// CREATE BOOKING AND BOOKING ITEMS
func (r *BookingRepository) Create(
	ctx context.Context,
	b *bookingdomain.Booking,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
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
			expires_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14
		)
	`

	_, err = tx.Exec(
		ctx,
		query,
		b.ID,
		b.BookingReference,
		b.EventID,
		sqlNullString(b.CustomerUserID),
		b.BuyerName,
		sqlNullString(b.BuyerEmail),
		sqlNullString(b.BuyerPhone),
		b.SalesChannel,
		sqlNullString(b.SoldByUserID),
		b.TotalAmount,
		"ETB", // Currency (from migration default)
		b.Status,
		sqlNullString(b.IdempotencyKey),
		b.ExpiresAt,
	)
	if err != nil {
		return mapDatabaseError(err)
	}

	itemQuery := `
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
	`

	for _, item := range b.Items {
		_, err = tx.Exec(
			ctx,
			itemQuery,
			item.ID,
			b.ID,
			item.EventID,
			item.TicketTypeID,
			item.Quantity,
			item.UnitPrice,
			item.Subtotal,
		)
		if err != nil {
			return mapDatabaseError(err)
		}
	}

	return tx.Commit(ctx)
}

// GET BOOKING BY ID
func (r *BookingRepository) GetByID(
	ctx context.Context,
	id string,
) (*bookingdomain.Booking, error) {
	return r.getBooking(ctx, "id", id)
}

// GET BOOKING BY REFERENCE
func (r *BookingRepository) GetByReference(
	ctx context.Context,
	reference string,
) (*bookingdomain.Booking, error) {
	return r.getBooking(ctx, "booking_reference", reference)
}

// GET BOOKINGS BY CUSTOMER USER ID
func (r *BookingRepository) GetByUserID(
	ctx context.Context,
	userID string,
) ([]*bookingdomain.Booking, error) {
	query := `
		SELECT ` + bookingColumns + `
		FROM bookings
		WHERE customer_user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]*bookingdomain.Booking, 0)

	for rows.Next() {
		var row bookingRow

		if err := scanBooking(rows, &row); err != nil {
			return nil, err
		}

		b := row.toDomain()

		items, err := r.getItems(ctx, b.ID)
		if err != nil {
			return nil, err
		}

		b.Items = items
		bookings = append(bookings, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

// GET BOOKING BY IDEMPOTENCY KEY
func (r *BookingRepository) GetByIdempotencyKey(
	ctx context.Context,
	key string,
) (*bookingdomain.Booking, error) {
	return r.getBooking(ctx, "idempotency_key", key)
}

// UPDATE BOOKING
func (r *BookingRepository) Update(
	ctx context.Context,
	b *bookingdomain.Booking,
) error {
	query := `
		UPDATE bookings
		SET
			buyer_name = $1,
			buyer_email = $2,
			buyer_phone = $3,
			status = $4,
			total_amount = $5,
			expires_at = $6,
			updated_at = NOW()
		WHERE id = $7
	`

	result, err := r.db.Exec(
		ctx,
		query,
		b.BuyerName,
		sqlNullString(b.BuyerEmail),
		sqlNullString(b.BuyerPhone),
		b.Status,
		b.TotalAmount,
		b.ExpiresAt,
		b.ID,
	)

	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return ErrBookingNotFound
	}

	return nil
}

// SHARED HELPER: GET ONE BOOKING
func (r *BookingRepository) getBooking(
	ctx context.Context,
	column string,
	value string,
) (*bookingdomain.Booking, error) {
	// The column is selected internally by repository methods,
	// never directly from a frontend request.
	query := `SELECT ` + bookingColumns + ` FROM bookings WHERE ` + column + ` = $1`

	var row bookingRow

	err := r.db.QueryRow(ctx, query, value).Scan(
		&row.ID,
		&row.BookingReference,
		&row.EventID,
		&row.CustomerUserID,
		&row.BuyerName,
		&row.BuyerEmail,
		&row.BuyerPhone,
		&row.SalesChannel,
		&row.SoldByUserID,
		&row.TotalAmount,
		&row.Currency,
		&row.Status,
		&row.IdempotencyKey,
		&row.ExpiresAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, err
	}

	b := row.toDomain()

	items, err := r.getItems(ctx, b.ID)
	if err != nil {
		return nil, err
	}

	b.Items = items

	return b, nil
}

// SHARED HELPER: GET BOOKING ITEMS
func (r *BookingRepository) getItems(
	ctx context.Context,
	bookingID string,
) ([]bookingdomain.BookingItem, error) {
	query := `
		SELECT
			id,
			booking_id,
			event_id,
			ticket_type_id,
			quantity,
			unit_price,
			subtotal
		FROM booking_items
		WHERE booking_id = $1
		ORDER BY id
	`

	rows, err := r.db.Query(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]bookingdomain.BookingItem, 0)

	for rows.Next() {
		var row bookingItemRow

		err := rows.Scan(
			&row.ID,
			&row.BookingID,
			&row.EventID,
			&row.TicketTypeID,
			&row.Quantity,
			&row.UnitPrice,
			&row.Subtotal,
		)
		if err != nil {
			return nil, err
		}

		items = append(items, row.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// SCAN A BOOKING ROW
func scanBooking(rows pgx.Rows, row *bookingRow) error {
	return rows.Scan(
		&row.ID,
		&row.BookingReference,
		&row.EventID,
		&row.CustomerUserID,
		&row.BuyerName,
		&row.BuyerEmail,
		&row.BuyerPhone,
		&row.SalesChannel,
		&row.SoldByUserID,
		&row.TotalAmount,
		&row.Currency,
		&row.Status,
		&row.IdempotencyKey,
		&row.ExpiresAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
}

// Helper function to convert empty strings to NULL for database
func sqlNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}
