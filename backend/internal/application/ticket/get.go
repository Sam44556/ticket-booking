package ticket

import (
	"context"
	"errors"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type GetUseCase struct {
	tickets    ticketdomain.Repository
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewGetUseCase(
	tickets ticketdomain.Repository,
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *GetUseCase {
	return &GetUseCase{
		tickets:    tickets,
		events:     events,
		organizers: organizers,
	}
}

func (uc *GetUseCase) Execute(
	ctx context.Context,
	userID string,
	ticketTypeID string,
) (*ticketdomain.TicketType, error) {

	// 1. Check organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return nil, err
	}

	// 2. Find the ticket type.
	ticketType, err := uc.tickets.GetByID(ctx, ticketTypeID)
	if err != nil {
		if errors.Is(err, ticketdomain.ErrTicketTypeNotFound) {
			return nil, ErrTicketTypeNotFound
		}
		return nil, err
	}

	// 3. Check event ownership.
	_, err = getOwnedEvent(
		ctx,
		uc.events,
		org.ID,
		ticketType.EventID,
	)
	if err != nil {
		return nil, err
	}

	return ticketType, nil
}
