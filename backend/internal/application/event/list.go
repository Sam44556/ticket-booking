package event

import (
	"context"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type ListUseCase struct {
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewListUseCase(
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *ListUseCase {
	return &ListUseCase{
		events:     events,
		organizers: organizers,
	}
}

func (uc *ListUseCase) Execute(
	ctx context.Context,
	userID string,
	userRole string,
) ([]*eventdomain.Event, error) {
	if userID == "" || userRole != "organizer" {
		return uc.events.GetPublished(ctx)
	}

	// 1. Find the approved organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return nil, err
	}

	// 2. Get all events belonging to that organizer.
	return uc.events.GetByOrganizerID(ctx, org.ID)
}
