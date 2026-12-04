package event

import "time"

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusCancelled Status = "cancelled"
)

type Category string

const (
	CategoryConcert    Category = "concert"
	CategoryConference Category = "conference"
	CategoryWorkshop   Category = "workshop"
	CategorySports     Category = "sports"
	CategoryOther      Category = "other"
)

type Event struct {
	ID           string
	OrganizerID  string
	Title        string
	Description  string
	Category     Category
	VenueName    string
	VenueAddress string
	StartsAt     time.Time
	EndsAt       time.Time
	EventImage   string
	Status       Status
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (e *Event) Validate() error {
	if e.OrganizerID == "" {
		return ErrOrganizerIDRequired
	}

	if e.Title == "" {
		return ErrTitleRequired
	}

	if e.VenueName == "" {
		return ErrVenueRequired
	}

	if e.StartsAt.IsZero() || e.EndsAt.IsZero() {
		return ErrInvalidEventDate
	}

	if !e.EndsAt.After(e.StartsAt) {
		return ErrInvalidEventDate
	}

	if e.Category != CategoryConcert &&
		e.Category != CategoryConference &&
		e.Category != CategoryWorkshop &&
		e.Category != CategorySports &&
		e.Category != CategoryOther {
		return ErrInvalidCategory
	}

	if e.Status != StatusDraft &&
		e.Status != StatusPublished &&
		e.Status != StatusCancelled {
		return ErrInvalidStatus
	}

	return nil
}

func (e *Event) Publish() error {
	if e.Status != StatusDraft {
		return ErrEventCannotBePublished
	}

	e.Status = StatusPublished
	return nil
}

func (e *Event) Cancel() error {
	if e.Status != StatusDraft && e.Status != StatusPublished {
		return ErrEventCannotBeCancelled
	}

	e.Status = StatusCancelled
	return nil
}

func (e *Event) CanSellTickets() bool {
	return e.Status == StatusPublished
}

func (e *Event) IsDraft() bool {
	return e.Status == StatusDraft
}

func (e *Event) IsPublished() bool {
	return e.Status == StatusPublished
}

func (e *Event) IsCancelled() bool {
	return e.Status == StatusCancelled
}
