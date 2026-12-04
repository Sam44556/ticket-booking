package event

import (
	"context"
	"errors"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type UpdateInput struct {
	UserID       string
	EventID      string
	Title        string
	Description  string
	Category     string
	VenueName    string
	VenueAddress string
	StartsAt     time.Time
	EndsAt       time.Time
	EventImage   string
}

type UpdateUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewUpdateUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *UpdateUseCase {
	return &UpdateUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *UpdateUseCase) Execute(
	ctx context.Context,
	input UpdateInput,
) (*eventdomain.Event, error) {

	// 1. Find the approved organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, input.UserID)
	if err != nil {
		return nil, err
	}

	// 2. Find the event and check ownership.
	existing, err := getOwnedEvent(
		ctx,
		uc.events,
		org.ID,
		input.EventID,
	)
	if err != nil {
		return nil, err
	}

	// 3. Change the event information.
	existing.Title = input.Title
	existing.Description = input.Description
	existing.Category = eventdomain.Category(input.Category)
	existing.VenueName = input.VenueName
	existing.VenueAddress = input.VenueAddress
	existing.StartsAt = input.StartsAt
	existing.EndsAt = input.EndsAt
	existing.EventImage = input.EventImage
	existing.UpdatedAt = time.Now()

	// 4. Validate the updated information.
	if err := existing.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 5. Save the changes.
	if err := uc.events.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
