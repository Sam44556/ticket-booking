package checkin

import "context"

type Repository interface {
	Create(ctx context.Context, checkIn *CheckIn) error

	GetByID(ctx context.Context, id string) (*CheckIn, error)

	GetByTicketID(ctx context.Context, ticketID string) (*CheckIn, error)

	GetByScannerUserID(
		ctx context.Context,
		scannerUserID string,
	) ([]CheckIn, error)
}
