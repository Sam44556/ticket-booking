package ticket

import (
	"context"
	"errors"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type UpdateInput struct {
	UserID        string
	TicketTypeID  string
	Name          string
	Type          string
	Description   string
	Price         int64
	QuantityTotal int
	MaxPerOrder   int
	SalesStartsAt *time.Time
	SalesEndsAt   *time.Time
	IsActive      bool
}

type UpdateUseCase struct {
	tickets    ticketdomain.Repository
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewUpdateUseCase(
	tickets ticketdomain.Repository,
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *UpdateUseCase {
	return &UpdateUseCase{
		tickets:    tickets,
		events:     events,
		organizers: organizers,
	}
}

func (uc *UpdateUseCase) Execute(
	ctx context.Context,
	input UpdateInput,
) (*ticketdomain.TicketType, error) {

	// 1. Check organizer.
	org, err := getApprovedOrganizer(ctx, uc.organizers, input.UserID)
	if err != nil {
		return nil, err
	}

	// 2. Get ticket type.
	existing, err := uc.tickets.GetByID(ctx, input.TicketTypeID)
	if err != nil {
		if errors.Is(err, ticketdomain.ErrTicketTypeNotFound) {
			return nil, ErrTicketTypeNotFound
		}
		return nil, err
	}

	// 3. Check that the event belongs to this organizer.
	_, err = getOwnedEvent(ctx, uc.events, org.ID, existing.EventID)
	if err != nil {
		return nil, err
	}

	// 4. Do not reduce inventory below already sold or reserved tickets.
	minimumQuantity := existing.QuantitySold + existing.QuantityReserved
	if input.QuantityTotal < minimumQuantity {
		return nil, ErrInvalidInput
	}

	// 5. Update editable fields.
	existing.Name = input.Name
	existing.Type = ticketdomain.Type(input.Type)
	existing.Description = input.Description
	existing.Price = input.Price
	existing.QuantityTotal = input.QuantityTotal
	existing.MaxPerOrder = input.MaxPerOrder
	existing.SalesStartsAt = input.SalesStartsAt
	existing.SalesEndsAt = input.SalesEndsAt
	existing.IsActive = input.IsActive
	existing.UpdatedAt = time.Now()

	// 6. Validate.
	if err := existing.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 7. Save changes.
	if err := uc.tickets.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
