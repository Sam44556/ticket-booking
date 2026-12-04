package ticket

import "context"

type Repository interface {
	Create(ctx context.Context, ticketType *TicketType) error

	GetByID(ctx context.Context, id string) (*TicketType, error)

	GetByEventID(ctx context.Context, eventID string) ([]*TicketType, error)

	Update(ctx context.Context, ticketType *TicketType) error

	Delete(ctx context.Context, id string) error
}
