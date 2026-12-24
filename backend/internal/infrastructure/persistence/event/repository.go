package event

import (
	"context"
	"database/sql"
	"errors"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

var _ eventdomain.Repository = (*EventRepository)(nil)

const eventColumns = `
	id,
	organizer_id,
	title,
	description,
	category,
	venue_name,
	venue_address,
	starts_at,
	ends_at,
	event_image,
	status,
	created_at,
	updated_at
`

// CREATE EVENT
func (r *EventRepository) Create(
	ctx context.Context,
	event *eventdomain.Event,
) error {
	query := `
		INSERT INTO events (
			id,
			organizer_id,
			title,
			description,
			category,
			venue_name,
			venue_address,
			starts_at,
			ends_at,
			event_image,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		event.ID,
		event.OrganizerID,
		event.Title,
		sqlNullString(event.Description),
		event.Category,
		event.VenueName,
		sqlNullString(event.VenueAddress),
		event.StartsAt,
		event.EndsAt,
		sqlNullString(event.EventImage),
		event.Status,
	)

	return mapDatabaseError(err)
}

// GET EVENT BY ID
func (r *EventRepository) GetByID(
	ctx context.Context,
	id string,
) (*eventdomain.Event, error) {
	query := `SELECT ` + eventColumns + ` FROM events WHERE id = $1`

	var row eventRow

	err := r.db.QueryRow(ctx, query, id).Scan(
		&row.ID,
		&row.OrganizerID,
		&row.Title,
		&row.Description,
		&row.Category,
		&row.VenueName,
		&row.VenueAddress,
		&row.StartsAt,
		&row.EndsAt,
		&row.EventImage,
		&row.Status,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, eventdomain.ErrEventNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

func (r *EventRepository) GetPublished(
	ctx context.Context,
) ([]*eventdomain.Event, error) {
	query := `
		SELECT ` + eventColumns + `
		FROM events
		WHERE status = $1
		ORDER BY starts_at ASC
	`
	rows, err := r.db.Query(ctx, query, eventdomain.StatusPublished)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*eventdomain.Event, 0)
	for rows.Next() {
		var row eventRow
		if err := rows.Scan(
			&row.ID,
			&row.OrganizerID,
			&row.Title,
			&row.Description,
			&row.Category,
			&row.VenueName,
			&row.VenueAddress,
			&row.StartsAt,
			&row.EndsAt,
			&row.EventImage,
			&row.Status,
			&row.CreatedAt,
			&row.UpdatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, row.toDomain())
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *EventRepository) GetPublishedByID(
	ctx context.Context,
	id string,
) (*eventdomain.Event, error) {
	query := `SELECT ` + eventColumns + ` FROM events WHERE id = $1 AND status = $2`
	var row eventRow
	err := r.db.QueryRow(ctx, query, id, eventdomain.StatusPublished).Scan(
		&row.ID,
		&row.OrganizerID,
		&row.Title,
		&row.Description,
		&row.Category,
		&row.VenueName,
		&row.VenueAddress,
		&row.StartsAt,
		&row.EndsAt,
		&row.EventImage,
		&row.Status,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, eventdomain.ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}
	return row.toDomain(), nil
}

// GET EVENTS BY ORGANIZER
func (r *EventRepository) GetByOrganizerID(
	ctx context.Context,
	organizerID string,
) ([]*eventdomain.Event, error) {
	query := `
		SELECT ` + eventColumns + `
		FROM events
		WHERE organizer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*eventdomain.Event, 0)

	for rows.Next() {
		var row eventRow

		err := rows.Scan(
			&row.ID,
			&row.OrganizerID,
			&row.Title,
			&row.Description,
			&row.Category,
			&row.VenueName,
			&row.VenueAddress,
			&row.StartsAt,
			&row.EndsAt,
			&row.EventImage,
			&row.Status,
			&row.CreatedAt,
			&row.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		events = append(events, row.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

// UPDATE EVENT
func (r *EventRepository) Update(
	ctx context.Context,
	event *eventdomain.Event,
) error {
	query := `
		UPDATE events
		SET
			title = $1,
			description = $2,
			category = $3,
			venue_name = $4,
			venue_address = $5,
			starts_at = $6,
			ends_at = $7,
			event_image = $8,
			status = $9,
			updated_at = NOW()
		WHERE id = $10
	`

	result, err := r.db.Exec(
		ctx,
		query,
		event.Title,
		sqlNullString(event.Description),
		event.Category,
		event.VenueName,
		sqlNullString(event.VenueAddress),
		event.StartsAt,
		event.EndsAt,
		sqlNullString(event.EventImage),
		event.Status,
		event.ID,
	)

	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return eventdomain.ErrEventNotFound
	}

	return nil
}

// DELETE EVENT
func (r *EventRepository) Delete(
	ctx context.Context,
	id string,
) error {
	query := `DELETE FROM events WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return eventdomain.ErrEventNotFound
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
