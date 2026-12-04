package event

import (
	"database/sql"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
)

type eventRow struct {
	ID           string
	OrganizerID  string
	Title        string
	Description  sql.NullString
	Category     string
	VenueName    string
	VenueAddress sql.NullString
	StartsAt     time.Time
	EndsAt       time.Time
	EventImage   sql.NullString
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (r *eventRow) toDomain() *eventdomain.Event {
	return &eventdomain.Event{
		ID:           r.ID,
		OrganizerID:  r.OrganizerID,
		Title:        r.Title,
		Description:  r.Description.String,
		Category:     eventdomain.Category(r.Category),
		VenueName:    r.VenueName,
		VenueAddress: r.VenueAddress.String,
		StartsAt:     r.StartsAt,
		EndsAt:       r.EndsAt,
		EventImage:   r.EventImage.String,
		Status:       eventdomain.Status(r.Status),
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}
