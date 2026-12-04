package ticket

import (
	"context"
	"errors"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type DeleteUseCase struct {
	tickets    ticketdomain.Repository
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewDeleteUseCase(
	tickets ticketdomain.Repository,
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *DeleteUseCase {
	return &DeleteUseCase{
		tickets:    tickets,
		events:     events,
		organizers: organizers,
	}
}

func (uc *DeleteUseCase) Execute(
	ctx context.Context,
	userID string,
	ticketTypeID string,
) error {

	// 1. Check organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, userID)
	if err != nil {
		return err
	}

	// 2. Get ticket type.
	existing, err := uc.tickets.GetByID(ctx, ticketTypeID)
	if err != nil {
		if errors.Is(err, ticketdomain.ErrTicketTypeNotFound) {
			return ErrTicketTypeNotFound
		}
		return err
	}

	// 3. Check event ownership.
	_, err = getOwnedEvent(ctx, uc.events, org.ID, existing.EventID)
	if err != nil {
		return err
	}

	// 4. Do not delete a ticket type with sales or reservations.
	if existing.QuantitySold > 0 || existing.QuantityReserved > 0 {
		return ErrCannotDeleteTicketType
	}

	// 5. Delete it.
	return uc.tickets.Delete(ctx, ticketTypeID)
}
