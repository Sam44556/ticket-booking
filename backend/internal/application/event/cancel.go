package event

import (
	"context"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type CancelUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewCancelUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *CancelUseCase {
	return &CancelUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *CancelUseCase) Execute(
	ctx context.Context,
	userID string,
	eventID string,
) (*eventdomain.Event, error) {

	// 1. Find the approved organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return nil, err
	}

	// 2. Find the event and check ownership.
	existing, err := getOwnedEvent(ctx, uc.events, org.ID, eventID)
	if err != nil {
		return nil, err
	}

	// 3. Cancel the event.
	if err := existing.Cancel(); err != nil {
		return nil, err
	}

	// 4. Update timestamp.
	existing.UpdatedAt = time.Now()

	// 5. Save the change.
	if err := uc.events.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
