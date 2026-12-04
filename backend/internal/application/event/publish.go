package event

import (
	"context"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type PublishUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewPublishUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *PublishUseCase {
	return &PublishUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *PublishUseCase) Execute(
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

	// 3. Change draft status to published.
	if err := existing.Publish(); err != nil {
		return nil, err
	}

	// 4. Update timestamp.
	existing.UpdatedAt = time.Now()

	// 5. Save the new status.
	if err := uc.events.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
