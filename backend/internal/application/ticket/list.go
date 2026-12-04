package ticket

import (
	"context"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type ListUseCase struct {
	tickets    ticketdomain.Repository
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewListUseCase(
	tickets ticketdomain.Repository,
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *ListUseCase {
	return &ListUseCase{
		tickets:    tickets,
		events:     events,
		organizers: organizers,
	}
}

func (uc *ListUseCase) Execute(
	ctx context.Context,
	userID string,
	eventID string,
) ([]*ticketdomain.TicketType, error) {

	// 1. Check organizer approval.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return nil, err
	}

	// 2. Check event ownership.
	_, err = getOwnedEvent(ctx, uc.events, org.ID, eventID)
	if err != nil {
		return nil, err
	}

	// 3. Get ticket types for this event.
	return uc.tickets.GetByEventID(ctx, eventID)
}
