package ticket

import (
	"context"
	"errors"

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
	userRole string,
	eventID string,
) ([]*ticketdomain.TicketType, error) {
	if userID == "" || userRole != "organizer" {
		event, err := uc.events.GetPublishedByID(ctx, eventID)
		if err != nil {
			if errors.Is(err, eventdomain.ErrEventNotFound) {
				return nil, ErrEventNotFound
			}
			return nil, err
		}
		if !event.IsPublished() {
			return nil, ErrEventNotFound
		}
		return uc.tickets.GetByEventID(ctx, eventID)
	}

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
