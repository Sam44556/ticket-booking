package event

import (
	"context"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type DeleteUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewDeleteUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *DeleteUseCase {
	return &DeleteUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *DeleteUseCase) Execute(
	ctx context.Context,
	userID string,
	eventID string,
) error {

	// 1. Find the approved organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return err
	}

	// 2. Find the event and check ownership.
	existing, err := getOwnedEvent(ctx, uc.events, org.ID, eventID)
	if err != nil {
		return err
	}

	// 3. Only draft events can be deleted.
	if existing.Status != eventdomain.StatusDraft {
		return ErrCannotDeletePublishedEvent
	}

	// 4. Delete the event from the database.
	return uc.events.Delete(ctx, eventID)
}
