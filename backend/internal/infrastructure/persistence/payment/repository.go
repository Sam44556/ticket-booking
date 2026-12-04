package payment

import (
	"context"
	"database/sql"
	"errors"

	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository struct {
	db *pgxpool.Pool
}

func NewPaymentRepository(db *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{
		db: db,
	}
}

// Go checks that this struct implements the domain interface.
var _ paymentdomain.Repository = (*PaymentRepository)(nil)

const paymentColumns = `
	id,
	booking_id,
	payment_method,
	status,
	amount,
	provider_reference,
	idempotency_key,
	processed_by_user_id,
	processed_at,
	created_at,
	updated_at
`

// CREATE PAYMENT
func (r *PaymentRepository) Create(
	ctx context.Context,
	p *paymentdomain.Payment,
) error {
	query := `
		INSERT INTO payments (
			id,
			booking_id,
			payment_method,
			status,
			amount,
			currency,
			provider_reference,
			idempotency_key,
			processed_by_user_id,
			processed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		p.ID,
		p.BookingID,
		p.Method,
		p.Status,
		p.Amount,
		"ETB", // Currency (from migration default)
		sqlNullString(p.ProviderReference),
		p.IdempotencyKey,
		sqlNullString(p.ProcessedByUserID),
		p.ProcessedAt,
	)

	return mapDatabaseError(err)
}

// GET PAYMENT BY ID
func (r *PaymentRepository) GetByID(
	ctx context.Context,
	id string,
) (*paymentdomain.Payment, error) {
	query := `
		SELECT ` + paymentColumns + `
		FROM payments
		WHERE id = $1
	`

	return r.getOne(ctx, query, id)
}

// GET PAYMENT ATTEMPTS BY BOOKING ID
func (r *PaymentRepository) GetByBookingID(
	ctx context.Context,
	bookingID string,
) ([]*paymentdomain.Payment, error) {
	query := `
		SELECT ` + paymentColumns + `
		FROM payments
		WHERE booking_id = $1
		ORDER BY created_at DESC
	`

	return r.getMany(ctx, query, bookingID)
}

// GET PAYMENT BY IDEMPOTENCY KEY
func (r *PaymentRepository) GetByIdempotencyKey(
	ctx context.Context,
	key string,
) (*paymentdomain.Payment, error) {
	query := `
		SELECT ` + paymentColumns + `
		FROM payments
		WHERE idempotency_key = $1
	`

	return r.getOne(ctx, query, key)
}

// GET SUCCESSFUL PAYMENT FOR A BOOKING
func (r *PaymentRepository) GetSuccessfulByBookingID(
	ctx context.Context,
	bookingID string,
) (*paymentdomain.Payment, error) {
	query := `
		SELECT ` + paymentColumns + `
		FROM payments
		WHERE booking_id = $1
		  AND status = 'succeeded'
		ORDER BY processed_at DESC NULLS LAST
		LIMIT 1
	`

	return r.getOne(ctx, query, bookingID)
}

// UPDATE PAYMENT
func (r *PaymentRepository) Update(
	ctx context.Context,
	p *paymentdomain.Payment,
) error {
	query := `
		UPDATE payments
		SET
			payment_method = $1,
			status = $2,
			amount = $3,
			provider_reference = $4,
			processed_by_user_id = $5,
			processed_at = $6,
			updated_at = NOW()
		WHERE id = $7
	`

	result, err := r.db.Exec(
		ctx,
		query,
		p.Method,
		p.Status,
		p.Amount,
		sqlNullString(p.ProviderReference),
		sqlNullString(p.ProcessedByUserID),
		p.ProcessedAt,
		p.ID,
	)

	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return ErrPaymentNotFound
	}

	return nil
}

// SHARED HELPER: GET ONE PAYMENT
func (r *PaymentRepository) getOne(
	ctx context.Context,
	query string,
	value string,
) (*paymentdomain.Payment, error) {
	var row paymentRow

	err := r.db.QueryRow(ctx, query, value).Scan(
		&row.ID,
		&row.BookingID,
		&row.Method,
		&row.Status,
		&row.Amount,
		&row.ProviderReference,
		&row.IdempotencyKey,
		&row.ProcessedByUserID,
		&row.ProcessedAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPaymentNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// SHARED HELPER: GET MULTIPLE PAYMENTS
func (r *PaymentRepository) getMany(
	ctx context.Context,
	query string,
	value string,
) ([]*paymentdomain.Payment, error) {
	rows, err := r.db.Query(ctx, query, value)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := make([]*paymentdomain.Payment, 0)

	for rows.Next() {
		var row paymentRow

		err := rows.Scan(
			&row.ID,
			&row.BookingID,
			&row.Method,
			&row.Status,
			&row.Amount,
			&row.ProviderReference,
			&row.IdempotencyKey,
			&row.ProcessedByUserID,
			&row.ProcessedAt,
			&row.CreatedAt,
			&row.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		payments = append(payments, row.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return payments, nil
}

// Helper function to convert empty strings to NULL for database
func sqlNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}
