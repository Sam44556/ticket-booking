package organizer

import (
	"context"
	"errors"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type ApproveUseCase struct {
	organizers organizer.Repository
	users      user.Repository
}

func NewApproveUseCase(
	organizers organizer.Repository,
	users user.Repository,
) *ApproveUseCase {
	return &ApproveUseCase{
		organizers: organizers,
		users:      users,
	}
}

func (uc *ApproveUseCase) Execute(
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

	// 4. Approve the organizer.
	if err := existing.Approve(); err != nil {
		return nil, err
	}

	// 5. Grant the organizer role before marking the application approved.
	// If saving the application fails, organizer routes remain blocked by its pending status.
	applicant, err := uc.users.GetByID(ctx, existing.UserID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	applicant.Role = user.RoleOrganizer
	applicant.IsActive = true
	applicant.UpdatedAt = time.Now()
	if err := uc.users.Update(ctx, applicant); err != nil {
		return nil, err
	}

	// 6. Update timestamp.
	existing.UpdatedAt = time.Now()

	// 7. Save the updated organizer.
	if err := uc.organizers.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
