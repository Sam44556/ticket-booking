package checkin

import (
	"context"
	"errors"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CheckInRepository struct {
	db *pgxpool.Pool
}

func NewCheckInRepository(db *pgxpool.Pool) *CheckInRepository {
	return &CheckInRepository{db: db}
}

var _ checkindomain.Repository = (*CheckInRepository)(nil)

func (r *CheckInRepository) Create(
	ctx context.Context,
	item *checkindomain.CheckIn,
) error {
	query := `
		INSERT INTO check_ins (
			id,
			ticket_id,
			scanner_user_id,
			checked_in_at,
			notes
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		item.ID,
		item.TicketID,
		item.ScannerUserID,
		item.CheckedInAt,
		item.Notes,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateCheckIn
		}
		return err
	}

	return nil
}

func (r *CheckInRepository) GetByID(
	ctx context.Context,
	id string,
) (*checkindomain.CheckIn, error) {
	query := `
		SELECT id, ticket_id, scanner_user_id, checked_in_at, notes
		FROM check_ins
		WHERE id = $1
	`

	item, err := scanCheckIn(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCheckInNotFound
	}
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *CheckInRepository) GetByTicketID(
	ctx context.Context,
	ticketID string,
) (*checkindomain.CheckIn, error) {
	query := `
		SELECT id, ticket_id, scanner_user_id, checked_in_at, notes
		FROM check_ins
		WHERE ticket_id = $1
	`

	item, err := scanCheckIn(r.db.QueryRow(ctx, query, ticketID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCheckInNotFound
	}
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *CheckInRepository) GetByScannerUserID(
	ctx context.Context,
	userID string,
) ([]checkindomain.CheckIn, error) {
	query := `
		SELECT id, ticket_id, scanner_user_id, checked_in_at, notes
		FROM check_ins
		WHERE scanner_user_id = $1
		ORDER BY checked_in_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []checkindomain.CheckIn

	for rows.Next() {
		item, err := scanCheckIn(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
