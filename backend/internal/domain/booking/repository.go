package booking

import "context"

type Repository interface {
	Create(ctx context.Context, booking *Booking) error

	GetByID(ctx context.Context, id string) (*Booking, error)

	GetByReference(ctx context.Context, reference string) (*Booking, error)

	GetByUserID(ctx context.Context, userID string) ([]*Booking, error)

	GetByIdempotencyKey(ctx context.Context, key string) (*Booking, error)

	Update(ctx context.Context, booking *Booking) error
}
