package payment

import "context"

type Repository interface {
	Create(ctx context.Context, payment *Payment) error

	GetByID(ctx context.Context, id string) (*Payment, error)

	GetByBookingID(ctx context.Context, bookingID string) ([]*Payment, error)

	GetByIdempotencyKey(ctx context.Context, key string) (*Payment, error)

	GetSuccessfulByBookingID(ctx context.Context, bookingID string) (*Payment, error)

	Update(ctx context.Context, payment *Payment) error
}
