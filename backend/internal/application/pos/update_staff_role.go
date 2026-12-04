package pos

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

type UpdateStaffRoleUseCase struct {
	organizers organizerdomain.Repository
	staff      posdomain.Repository
}

func NewUpdateStaffRoleUseCase(
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
) *UpdateStaffRoleUseCase {
	return &UpdateStaffRoleUseCase{
		organizers: organizers,
		staff:      staff,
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

	staff.StaffRole = input.NewRole

	return uc.staff.UpdateRole(ctx, staff.ID, input.NewRole)
}
