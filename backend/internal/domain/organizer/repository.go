package organizer

import "context"

type Repository interface {
	Create(ctx context.Context, organizer *Organizer) error

	GetByID(ctx context.Context, id string) (*Organizer, error)

	GetByUserID(ctx context.Context, userID string) (*Organizer, error)

	Update(ctx context.Context, organizer *Organizer) error
}
