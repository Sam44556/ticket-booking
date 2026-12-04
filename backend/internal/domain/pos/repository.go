package pos

import "context"

type Repository interface {
	Create(ctx context.Context, staff *Staff) error

	GetByID(ctx context.Context, id string) (*Staff, error)

	GetByUserAndOrganizer(
		ctx context.Context,
		userID string,
		organizerID string,
	) (*Staff, error)

	GetByOrganizerID(
		ctx context.Context,
		organizerID string,
	) ([]*Staff, error)

	UpdateRole(
		ctx context.Context,
		id string,
		role StaffRole,
	) error

	Delete(ctx context.Context, id string) error
}
