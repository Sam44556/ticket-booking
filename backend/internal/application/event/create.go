package event

import (
	"context"
	"errors"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/google/uuid"
)

type CreateInput struct {
	UserID       string
	Title        string
	Description  string
	Category     string
	VenueName    string
	VenueAddress string
	StartsAt     time.Time
	EndsAt       time.Time
	EventImage   string
}

type CreateUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewCreateUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *CreateUseCase {
	return &CreateUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *CreateUseCase) Execute(
	ctx context.Context,
	input CreateInput,
) (*eventdomain.Event, error) {

	// 1. Find the organizer and check approval.
	org, err := getApprovedOrganizer(ctx, uc.organizers, input.UserID)
	if err != nil {
		return nil, err
	}

	// 2. Build the event.
	now := time.Now()
	newEvent := &eventdomain.Event{
		ID:           uuid.New().String(),
		OrganizerID:  org.ID,
		Title:        input.Title,
		Description:  input.Description,
		Category:     eventdomain.Category(input.Category),
		VenueName:    input.VenueName,
		VenueAddress: input.VenueAddress,
		StartsAt:     input.StartsAt,
		EndsAt:       input.EndsAt,
		EventImage:   input.EventImage,
		Status:       eventdomain.StatusDraft,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// 3. Validate event information.
	if err := newEvent.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 4. Save the event.
	if err := uc.events.Create(ctx, newEvent); err != nil {
		return nil, err
	}

	return newEvent, nil
}
