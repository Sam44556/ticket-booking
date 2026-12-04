package payout

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	payoutapp "github.com/Sam44556/ticket-booking/backend/internal/application/payout"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PayoutTransactionManager struct {
	db *pgxpool.Pool
}

func NewPayoutTransactionManager(db *pgxpool.Pool) *PayoutTransactionManager {
	return &PayoutTransactionManager{db: db}
}

var _ payoutapp.PayoutTransaction = (*PayoutTransactionManager)(nil)

// RequestPayout atomically:
// 1. Locks the organizer's balance
// 2. Checks sufficient available balance
// 3. Moves amount from available to pending
// 4. Creates the payout request
// 5. Records a payout_reserved balance transaction
func (m *PayoutTransactionManager) RequestPayout(
	ctx context.Context,
	payout *payoutdomain.Payout,
	now time.Time,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Lock the balance row
	var balance payoutdomain.OrganizerBalance

	err = tx.QueryRow(ctx, `
		SELECT id, organizer_id, currency, available_amount,
			   pending_payout_amount, created_at, updated_at
		FROM organizer_balances
		WHERE id = $1
		FOR UPDATE
	`, payout.BalanceID).Scan(
		&balance.ID,
		&balance.OrganizerID,
		&balance.Currency,
		&balance.AvailableAmount,
		&balance.PendingPayoutAmount,
		&balance.CreatedAt,
		&balance.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBalanceNotFound
	}
	if err != nil {
		return err
	}

	// 2. Check sufficient balance
	if balance.AvailableAmount < payout.Amount {
		return ErrInsufficientBalance
	}

	// 3. Reserve the payout amount
	balance.AvailableAmount -= payout.Amount
	balance.PendingPayoutAmount += payout.Amount
	balance.UpdatedAt = now

	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET available_amount = $2,
			pending_payout_amount = $3,
			updated_at = $4
		WHERE id = $1
	`, balance.ID, balance.AvailableAmount, balance.PendingPayoutAmount, balance.UpdatedAt)

	if err != nil {
		return err
	}

	// 4. Create the payout request
	destinationJSON, err := json.Marshal(payout.DestinationDetails)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO payouts (
			id, payout_reference, organizer_id, balance_id,
			requested_by_user_id, reviewed_by_user_id, amount, currency,
			payout_method, destination_details, status, admin_note,
			external_reference, requested_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`,
		payout.ID,
		payout.PayoutReference,
		payout.OrganizerID,
		payout.BalanceID,
		payout.RequestedBy,
		payout.ReviewedBy,
		payout.Amount,
		payout.Currency,
		payout.Method,
		destinationJSON,
		payout.Status,
		payout.AdminNote,
		payout.ExternalReference,
		payout.CreatedAt,
		payout.UpdatedAt,
	)

	if err != nil {
		return err
	}

	// 5. Record balance transaction
	transactionID := uuid.NewString()

	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			id, organizer_id, balance_id, transaction_type, amount,
			currency, source_type, source_id, description, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		transactionID,
		payout.OrganizerID,
		payout.BalanceID,
		payoutdomain.TransactionPayoutReserved,
		payout.Amount,
		payout.Currency,
		"payout",
		payout.ID,
		"Payout reserved",
		now,
	)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ApprovePayout atomically:
// 1. Locks and retrieves the payout
// 2. Validates it's pending
// 3. Updates status to approved
// 4. Records reviewed_by and timestamp
func (m *PayoutTransactionManager) ApprovePayout(
	ctx context.Context,
	payoutID string,
	adminUserID string,
	now time.Time,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Lock the payout row
	var status string

	err = tx.QueryRow(ctx, `
		SELECT status
		FROM payouts
		WHERE id = $1
		FOR UPDATE
	`, payoutID).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPayoutNotFound
	}
	if err != nil {
		return err
	}

	// 2. Validate status
	if status != string(payoutdomain.StatusPending) {
		return ErrInvalidPayoutStatus
	}

	// 3. Update to approved
	_, err = tx.Exec(ctx, `
		UPDATE payouts
		SET status = $2,
			reviewed_by_user_id = $3,
			updated_at = $4
		WHERE id = $1
	`, payoutID, adminUserID, payoutdomain.StatusApproved, now)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// RejectPayout atomically:
// 1. Locks the payout
// 2. Validates it's pending
// 3. Locks the balance
// 4. Releases the reserved amount back to available
// 5. Updates payout status to rejected
// 6. Records a payout_released balance transaction
func (m *PayoutTransactionManager) RejectPayout(
	ctx context.Context,
	payoutID string,
	adminUserID string,
	adminNote string,
	now time.Time,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Lock the payout row
	var payout payoutdomain.Payout
	var destinationJSON []byte

	err = tx.QueryRow(ctx, `
		SELECT id, payout_reference, organizer_id, balance_id,
			   requested_by_user_id, reviewed_by_user_id, amount, currency,
			   payout_method, destination_details, status, admin_note,
			   external_reference, requested_at, updated_at
		FROM payouts
		WHERE id = $1
		FOR UPDATE
	`, payoutID).Scan(
		&payout.ID,
		&payout.PayoutReference,
		&payout.OrganizerID,
		&payout.BalanceID,
		&payout.RequestedBy,
		&payout.ReviewedBy,
		&payout.Amount,
		&payout.Currency,
		&payout.Method,
		&destinationJSON,
		&payout.Status,
		&payout.AdminNote,
		&payout.ExternalReference,
		&payout.CreatedAt,
		&payout.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPayoutNotFound
	}
	if err != nil {
		return err
	}

	// 2. Validate status
	if payout.Status != payoutdomain.StatusPending {
		return ErrInvalidPayoutStatus
	}

	// 3. Lock the balance
	var balance payoutdomain.OrganizerBalance

	err = tx.QueryRow(ctx, `
		SELECT id, organizer_id, currency, available_amount,
			   pending_payout_amount, created_at, updated_at
		FROM organizer_balances
		WHERE id = $1
		FOR UPDATE
	`, payout.BalanceID).Scan(
		&balance.ID,
		&balance.OrganizerID,
		&balance.Currency,
		&balance.AvailableAmount,
		&balance.PendingPayoutAmount,
		&balance.CreatedAt,
		&balance.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBalanceNotFound
	}
	if err != nil {
		return err
	}

	// 4. Release the payout amount
	balance.PendingPayoutAmount -= payout.Amount
	balance.AvailableAmount += payout.Amount
	balance.UpdatedAt = now

	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET available_amount = $2,
			pending_payout_amount = $3,
			updated_at = $4
		WHERE id = $1
	`, balance.ID, balance.AvailableAmount, balance.PendingPayoutAmount, balance.UpdatedAt)

	if err != nil {
		return err
	}

	// 5. Update payout to rejected
	_, err = tx.Exec(ctx, `
		UPDATE payouts
		SET status = $2,
			reviewed_by_user_id = $3,
			admin_note = $4,
			updated_at = $5
		WHERE id = $1
	`, payoutID, payoutdomain.StatusRejected, adminUserID, adminNote, now)

	if err != nil {
		return err
	}

	// 6. Record balance transaction
	transactionID := uuid.NewString()

	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			id, organizer_id, balance_id, transaction_type, amount,
			currency, source_type, source_id, description, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		transactionID,
		payout.OrganizerID,
		payout.BalanceID,
		payoutdomain.TransactionPayoutReleased,
		payout.Amount,
		payout.Currency,
		"payout",
		payout.ID,
		"Payout rejected and released",
		now,
	)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// MarkPayoutPaid atomically:
// 1. Locks the payout
// 2. Validates it's approved
// 3. Locks the balance
// 4. Removes amount from pending (already paid out)
// 5. Updates payout status to paid
// 6. Records a payout_paid balance transaction
func (m *PayoutTransactionManager) MarkPayoutPaid(
	ctx context.Context,
	payoutID string,
	externalReference string,
	now time.Time,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Lock the payout row
	var payout payoutdomain.Payout
	var destinationJSON []byte

	err = tx.QueryRow(ctx, `
		SELECT id, payout_reference, organizer_id, balance_id,
			   requested_by_user_id, reviewed_by_user_id, amount, currency,
			   payout_method, destination_details, status, admin_note,
			   external_reference, requested_at, updated_at
		FROM payouts
		WHERE id = $1
		FOR UPDATE
	`, payoutID).Scan(
		&payout.ID,
		&payout.PayoutReference,
		&payout.OrganizerID,
		&payout.BalanceID,
		&payout.RequestedBy,
		&payout.ReviewedBy,
		&payout.Amount,
		&payout.Currency,
		&payout.Method,
		&destinationJSON,
		&payout.Status,
		&payout.AdminNote,
		&payout.ExternalReference,
		&payout.CreatedAt,
		&payout.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPayoutNotFound
	}
	if err != nil {
		return err
	}

	// 2. Validate status
	if payout.Status != payoutdomain.StatusApproved {
		return ErrInvalidPayoutStatus
	}

	// 3. Lock the balance
	var balance payoutdomain.OrganizerBalance

	err = tx.QueryRow(ctx, `
		SELECT id, organizer_id, currency, available_amount,
			   pending_payout_amount, created_at, updated_at
		FROM organizer_balances
		WHERE id = $1
		FOR UPDATE
	`, payout.BalanceID).Scan(
		&balance.ID,
		&balance.OrganizerID,
		&balance.Currency,
		&balance.AvailableAmount,
		&balance.PendingPayoutAmount,
		&balance.CreatedAt,
		&balance.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBalanceNotFound
	}
	if err != nil {
		return err
	}

	// 4. Complete the payout (remove from pending)
	balance.PendingPayoutAmount -= payout.Amount
	balance.UpdatedAt = now

	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET pending_payout_amount = $2,
			updated_at = $3
		WHERE id = $1
	`, balance.ID, balance.PendingPayoutAmount, balance.UpdatedAt)

	if err != nil {
		return err
	}

	// 5. Update payout to paid
	_, err = tx.Exec(ctx, `
		UPDATE payouts
		SET status = $2,
			external_reference = $3,
			updated_at = $4
		WHERE id = $1
	`, payoutID, payoutdomain.StatusPaid, externalReference, now)

	if err != nil {
		return err
	}

	// 6. Record balance transaction
	transactionID := uuid.NewString()

	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			id, organizer_id, balance_id, transaction_type, amount,
			currency, source_type, source_id, description, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		transactionID,
		payout.OrganizerID,
		payout.BalanceID,
		payoutdomain.TransactionPayoutPaid,
		payout.Amount,
		payout.Currency,
		"payout",
		payout.ID,
		"Payout completed",
		now,
	)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// MarkPayoutFailed atomically:
// 1. Locks the payout
// 2. Validates it's approved
// 3. Locks the balance
// 4. Returns amount from pending to available
// 5. Updates payout status to failed
// 6. Records a payout_released balance transaction
func (m *PayoutTransactionManager) MarkPayoutFailed(
	ctx context.Context,
	payoutID string,
	adminNote string,
	now time.Time,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Lock the payout row
	var payout payoutdomain.Payout
	var destinationJSON []byte

	err = tx.QueryRow(ctx, `
		SELECT id, payout_reference, organizer_id, balance_id,
			   requested_by_user_id, reviewed_by_user_id, amount, currency,
			   payout_method, destination_details, status, admin_note,
			   external_reference, requested_at, updated_at
		FROM payouts
		WHERE id = $1
		FOR UPDATE
	`, payoutID).Scan(
		&payout.ID,
		&payout.PayoutReference,
		&payout.OrganizerID,
		&payout.BalanceID,
		&payout.RequestedBy,
		&payout.ReviewedBy,
		&payout.Amount,
		&payout.Currency,
		&payout.Method,
		&destinationJSON,
		&payout.Status,
		&payout.AdminNote,
		&payout.ExternalReference,
		&payout.CreatedAt,
		&payout.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPayoutNotFound
	}
	if err != nil {
		return err
	}

	// 2. Validate status
	if payout.Status != payoutdomain.StatusApproved {
		return ErrInvalidPayoutStatus
	}

	// 3. Lock the balance
	var balance payoutdomain.OrganizerBalance

	err = tx.QueryRow(ctx, `
		SELECT id, organizer_id, currency, available_amount,
			   pending_payout_amount, created_at, updated_at
		FROM organizer_balances
		WHERE id = $1
		FOR UPDATE
	`, payout.BalanceID).Scan(
		&balance.ID,
		&balance.OrganizerID,
		&balance.Currency,
		&balance.AvailableAmount,
		&balance.PendingPayoutAmount,
		&balance.CreatedAt,
		&balance.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBalanceNotFound
	}
	if err != nil {
		return err
	}

	// 4. Return the payout amount to available
	balance.PendingPayoutAmount -= payout.Amount
	balance.AvailableAmount += payout.Amount
	balance.UpdatedAt = now

	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET available_amount = $2,
			pending_payout_amount = $3,
			updated_at = $4
		WHERE id = $1
	`, balance.ID, balance.AvailableAmount, balance.PendingPayoutAmount, balance.UpdatedAt)

	if err != nil {
		return err
	}

	// 5. Update payout to failed
	_, err = tx.Exec(ctx, `
		UPDATE payouts
		SET status = $2,
			admin_note = $3,
			updated_at = $4
		WHERE id = $1
	`, payoutID, payoutdomain.StatusFailed, adminNote, now)

	if err != nil {
		return err
	}

	// 6. Record balance transaction
	transactionID := uuid.NewString()

	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			id, organizer_id, balance_id, transaction_type, amount,
			currency, source_type, source_id, description, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		transactionID,
		payout.OrganizerID,
		payout.BalanceID,
		payoutdomain.TransactionPayoutReleased,
		payout.Amount,
		payout.Currency,
		"payout",
		payout.ID,
		"Payout failed and released",
		now,
	)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
