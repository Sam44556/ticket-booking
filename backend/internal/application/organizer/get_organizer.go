package organizer

import (
	"context"
	"errors"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type GetOrganizerUseCase struct {
	organizers organizer.Repository
	users      user.Repository
}

func NewGetOrganizerUseCase(
	organizers organizer.Repository,
	users user.Repository,
) *GetOrganizerUseCase {
	return &GetOrganizerUseCase{
		organizers: organizers,
		users:      users,
	}
}

func (uc *GetOrganizerUseCase) Execute(
	ctx context.Context,
	adminID string,
	organizerID string,
) (*organizer.Organizer, error) {

	// 1. Check that the requester exists.
	admin, err := uc.users.GetByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 2. Only admins can view other organizers.
	if admin.Role != user.RoleAdmin {
		return nil, ErrUnauthorized
	}

	// 3. Get the requested organizer.
	result, err := uc.organizers.GetByID(ctx, organizerID)
	if err != nil {
		if errors.Is(err, organizer.ErrOrganizerNotFound) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}

	return result, nil
}
