package event

import (
	"context"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type GetUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewGetUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *GetUseCase {
	return &GetUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *GetUseCase) Execute(
	ctx context.Context,
	userID string,
	userRole string,
	eventID string,
) (*eventdomain.Event, error) {
	if userID == "" || userRole != "organizer" {
		return uc.events.GetPublishedByID(ctx, eventID)
	}

	// 1. Find the approved organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return nil, err
	}

	// 2. Get the event and check ownership.
	return getOwnedEvent(ctx, uc.events, org.ID, eventID)
}
