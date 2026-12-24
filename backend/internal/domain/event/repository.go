package event

import "context"

type Repository interface {
	Create(ctx context.Context, event *Event) error

	GetByID(ctx context.Context, id string) (*Event, error)

	GetByOrganizerID(ctx context.Context, organizerID string) ([]*Event, error)
	GetPublished(ctx context.Context) ([]*Event, error)
	GetPublishedByID(ctx context.Context, id string) (*Event, error)

	Update(ctx context.Context, event *Event) error

	Delete(ctx context.Context, id string) error
}
