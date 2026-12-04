package checkin

import (
	"context"
	"errors"
	"time"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CheckInTransaction struct {
	db *pgxpool.Pool
}

func NewCheckInTransaction(db *pgxpool.Pool) *CheckInTransaction {
	return &CheckInTransaction{db: db}
}

func (r *CheckInTransaction) CheckInTicket(
	ctx context.Context,
	ticketID string,
	scannerUserID string,
	notes string,
	now time.Time,
) (*checkindomain.CheckIn, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Lock the ticket row.
	var status string

	err = tx.QueryRow(ctx, `
		SELECT status
		FROM tickets
		WHERE id = $1
		FOR UPDATE
	`, ticketID).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}

	// 2. Reject tickets that have already been used.
	if status == "used" {
		return nil, ErrTicketAlreadyUsed
	}

	// 3. Reject tickets that are not valid.
	if status != "valid" {
		return nil, ErrTicketNotValid
	}

	// 4. Mark the ticket as used.
	_, err = tx.Exec(ctx, `
		UPDATE tickets
		SET status = 'used'
		WHERE id = $1
	`, ticketID)

	if err != nil {
		return nil, err
	}

	// 5. Create the check-in record.
	item := &checkindomain.CheckIn{
		TicketID:      ticketID,
		ScannerUserID: scannerUserID,
		CheckedInAt:   now,
		Notes:         notes,
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO check_ins (
			ticket_id,
			scanner_user_id,
			checked_in_at,
			notes
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`,
		item.TicketID,
		item.ScannerUserID,
		item.CheckedInAt,
		item.Notes,
	).Scan(&item.ID)

	if err != nil {
		return nil, err
	}

	// 6. Save both changes together.
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return item, nil
}
