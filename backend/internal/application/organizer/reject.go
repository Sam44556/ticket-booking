package organizer

import (
	"context"
	"errors"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type RejectUseCase struct {
	organizers organizer.Repository
	users      user.Repository
}

func NewRejectUseCase(
	organizers organizer.Repository,
	users user.Repository,
) *RejectUseCase {
	return &RejectUseCase{
		organizers: organizers,
		users:      users,
	}
}

func (uc *RejectUseCase) Execute(
	ctx context.Context,
	adminID string,
	organizerID string,
) (*organizer.Organizer, error) {

	// 1. Find the user making this request.
	admin, err := uc.users.GetByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 2. Check that the user is an admin.
	if admin.Role != user.RoleAdmin {
		return nil, ErrUnauthorized
	}

	// 3. Find the organizer.
	existing, err := uc.organizers.GetByID(ctx, organizerID)
	if err != nil {
		if errors.Is(err, organizer.ErrOrganizerNotFound) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}

	// 4. Reject the organizer.
	if err := existing.Reject(); err != nil {
		return nil, err
	}

	// 5. Update timestamp.
	existing.UpdatedAt = time.Now()

	// 6. Save the updated organizer.
	if err := uc.organizers.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
