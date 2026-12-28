package payout

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PayoutRepository struct {
	db *pgxpool.Pool
}

func NewPayoutRepository(db *pgxpool.Pool) *PayoutRepository {
	return &PayoutRepository{db: db}
}

var _ payoutdomain.Repository = (*PayoutRepository)(nil)

const payoutColumns = `
	id,
	payout_reference,
	organizer_id,
	balance_id,
	requested_by_user_id,
	reviewed_by_user_id,
	amount,
	currency,
	payout_method,
	destination_details,
	status,
	admin_note,
	external_reference,
	requested_at,
	updated_at
`

func nullableString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func (r *PayoutRepository) CreatePayout(
	ctx context.Context,
	item *payoutdomain.Payout,
) error {
	destinationJSON, err := json.Marshal(item.DestinationDetails)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO payouts (
			id, payout_reference, organizer_id, balance_id,
			requested_by_user_id, reviewed_by_user_id, amount, currency,
			payout_method, destination_details, status, admin_note,
			external_reference, requested_at, updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13, $14, $15
		)
	`

	_, err = r.db.Exec(ctx, query,
		item.ID,
		item.PayoutReference,
		item.OrganizerID,
		item.BalanceID,
		item.RequestedBy,
		nullableString(item.ReviewedBy),
		item.Amount,
		item.Currency,
		item.Method,
		destinationJSON,
		item.Status,
		nullableString(item.AdminNote),
		nullableString(item.ExternalReference),
		item.CreatedAt,
		item.UpdatedAt,
	)

	return err
}

func (r *PayoutRepository) GetPayoutByID(
	ctx context.Context,
	id string,
) (*payoutdomain.Payout, error) {
	query := `SELECT ` + payoutColumns + ` FROM payouts WHERE id = $1`

	item, err := scanPayout(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPayoutNotFound
	}
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *PayoutRepository) GetPayoutByReference(
	ctx context.Context,
	reference string,
) (*payoutdomain.Payout, error) {
	query := `SELECT ` + payoutColumns + ` FROM payouts WHERE payout_reference = $1`

	item, err := scanPayout(r.db.QueryRow(ctx, query, reference))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPayoutNotFound
	}
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *PayoutRepository) GetPayoutsByOrganizerID(
	ctx context.Context,
	organizerID string,
) ([]payoutdomain.Payout, error) {
	query := `
		SELECT ` + payoutColumns + `
		FROM payouts
		WHERE organizer_id = $1
		ORDER BY requested_at DESC
	`

	return r.getPayouts(ctx, query, organizerID)
}

func (r *PayoutRepository) GetPayoutsByStatus(
	ctx context.Context,
	status payoutdomain.PayoutStatus,
) ([]payoutdomain.Payout, error) {
	query := `
		SELECT ` + payoutColumns + `
		FROM payouts
		WHERE status = $1
		ORDER BY requested_at ASC
	`

	return r.getPayouts(ctx, query, status)
}

func (r *PayoutRepository) getPayouts(
	ctx context.Context,
	query string,
	arg any,
) ([]payoutdomain.Payout, error) {
	rows, err := r.db.Query(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []payoutdomain.Payout

	for rows.Next() {
		item, err := scanPayout(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	return items, rows.Err()
}

func (r *PayoutRepository) UpdatePayout(
	ctx context.Context,
	item *payoutdomain.Payout,
) error {
	destinationJSON, err := json.Marshal(item.DestinationDetails)
	if err != nil {
		return err
	}

	query := `
		UPDATE payouts
		SET reviewed_by_user_id = $2,
			status = $3,
			admin_note = $4,
			external_reference = $5,
			destination_details = $6,
			updated_at = $7
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		item.ID,
		nullableString(item.ReviewedBy),
		item.Status,
		nullableString(item.AdminNote),
		nullableString(item.ExternalReference),
		destinationJSON,
		item.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrPayoutNotFound
	}

	return nil
}

func (r *PayoutRepository) GetBalanceByOrganizerID(
	ctx context.Context,
	organizerID string,
	currency string,
) (*payoutdomain.OrganizerBalance, error) {
	query := `
		SELECT id, organizer_id, currency, available_amount::bigint,
			   pending_payout_amount::bigint, created_at, updated_at
		FROM organizer_balances
		WHERE organizer_id = $1 AND currency = $2
	`

	item, err := scanBalance(r.db.QueryRow(ctx, query, organizerID, currency))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBalanceNotFound
	}
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *PayoutRepository) UpdateBalance(
	ctx context.Context,
	item *payoutdomain.OrganizerBalance,
) error {
	query := `
		UPDATE organizer_balances
		SET available_amount = $2,
			pending_payout_amount = $3,
			updated_at = $4
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query,
		item.ID,
		item.AvailableAmount,
		item.PendingPayoutAmount,
		item.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrBalanceNotFound
	}

	return nil
}

func (r *PayoutRepository) CreateBalanceTransaction(
	ctx context.Context,
	item *payoutdomain.BalanceTransaction,
) error {
	query := `
		INSERT INTO balance_transactions (
			id, organizer_id, balance_id, transaction_type, amount,
			currency, source_type, source_id, description, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.Exec(ctx, query,
		item.ID,
		item.OrganizerID,
		item.BalanceID,
		item.Type,
		item.Amount,
		item.Currency,
		item.SourceType,
		item.SourceID,
		nullableString(item.Description),
		item.CreatedAt,
	)

	return err
}

func (r *PayoutRepository) GetTransactionsByOrganizerID(
	ctx context.Context,
	organizerID string,
) ([]payoutdomain.BalanceTransaction, error) {
	query := `
		SELECT id, organizer_id, balance_id, transaction_type, amount::bigint,
			   currency, source_type, source_id, description, created_at
		FROM balance_transactions
		WHERE organizer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []payoutdomain.BalanceTransaction

	for rows.Next() {
		item, err := scanBalanceTransaction(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	return items, rows.Err()
}
