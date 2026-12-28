package pos

import (
	"context"
	"time"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type UpdateStaffRoleUseCase struct {
	organizers organizerdomain.Repository
	staff      posdomain.Repository
	users      userdomain.Repository
}

func NewUpdateStaffRoleUseCase(
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
	users userdomain.Repository,
) *UpdateStaffRoleUseCase {
	return &UpdateStaffRoleUseCase{
		organizers: organizers,
		staff:      staff,
		users:      users,
	}
}

type UpdateStaffRoleInput struct {
	OrganizerUserID string
	StaffUserID     string
	NewRole         posdomain.StaffRole
}

func (uc *UpdateStaffRoleUseCase) Execute(
	ctx context.Context,
	input UpdateStaffRoleInput,
) error {
	organizer, err := uc.organizers.GetByUserID(ctx, input.OrganizerUserID)
	if err != nil {
		return ErrOrganizerNotFound
	}

	if !organizer.CanManageEvents() {
		return ErrUnauthorized
	}

	if input.NewRole != posdomain.RolePOSOperator &&
		input.NewRole != posdomain.RoleScanner {
		return ErrInvalidStaffRole
	}

	staff, err := uc.staff.GetByUserAndOrganizer(
		ctx,
		input.StaffUserID,
		organizer.ID,
	)
	if err != nil {
		return ErrStaffNotFound
	}

	if err := uc.staff.UpdateRole(ctx, staff.ID, input.NewRole); err != nil {
		return err
	}

	if uc.users != nil {
		if staffUser, userErr := uc.users.GetByID(ctx, input.StaffUserID); userErr == nil && staffUser != nil {
			staffUser.Role = userdomain.Role(input.NewRole)
			staffUser.UpdatedAt = time.Now()
			if err := uc.users.Update(ctx, staffUser); err != nil {
				return err
			}
		}
	}

	return nil
}
