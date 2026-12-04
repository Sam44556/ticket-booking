package ticket

import (
	"context"
	"errors"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
	"github.com/google/uuid"
)

type CreateInput struct {
	UserID        string
	EventID       string
	Name          string
	Type          string
	Description   string
	Price         int64
	QuantityTotal int
	MaxPerOrder   int
	SalesStartsAt *time.Time
	SalesEndsAt   *time.Time
}

type CreateUseCase struct {
	tickets    ticketdomain.Repository
	events     eventdomain.Repository
	organizers organizerdomain.Repository
}

func NewCreateUseCase(
	tickets ticketdomain.Repository,
	events eventdomain.Repository,
	organizers organizerdomain.Repository,
) *CreateUseCase {
	return &CreateUseCase{
		tickets:    tickets,
		events:     events,
		organizers: organizers,
	}
}

func (uc *CreateUseCase) Execute(
	ctx context.Context,
	input CreateInput,
) (*ticketdomain.TicketType, error) {

	// 1. Check organizer approval.
	org, err := getApprovedOrganizer(ctx, uc.organizers, input.UserID)
	if err != nil {
		return nil, err
	}

	// 2. Check that the event belongs to this organizer.
	_, err = getOwnedEvent(ctx, uc.events, org.ID, input.EventID)
	if err != nil {
		return nil, err
	}

	// 3. Create the ticket type.
	now := time.Now()
	newTicketType := &ticketdomain.TicketType{
		ID:               uuid.New().String(),
		EventID:          input.EventID,
		Name:             input.Name,
		Type:             ticketdomain.Type(input.Type),
		Description:      input.Description,
		Price:            input.Price,
		QuantityTotal:    input.QuantityTotal,
		QuantitySold:     0,
		QuantityReserved: 0,
		MaxPerOrder:      input.MaxPerOrder,
		SalesStartsAt:    input.SalesStartsAt,
		SalesEndsAt:      input.SalesEndsAt,
		IsActive:         true,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	// 4. Validate.
	if err := newTicketType.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 5. Save to PostgreSQL.
	if err := uc.tickets.Create(ctx, newTicketType); err != nil {
		return nil, err
	}

	return newTicketType, nil
}
