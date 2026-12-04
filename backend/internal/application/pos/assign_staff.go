package pos

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type AssignStaffUseCase struct {
	users      userdomain.Repository
	organizers organizerdomain.Repository
	staff      posdomain.Repository
}

func NewAssignStaffUseCase(
	users userdomain.Repository,
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
) *AssignStaffUseCase {
	return &AssignStaffUseCase{
		users:      users,
		organizers: organizers,
		staff:      staff,
	}
}

type AssignStaffInput struct {
	OrganizerUserID string
	StaffUserID     string
	Role            posdomain.StaffRole
}

func (uc *AssignStaffUseCase) Execute(
	ctx context.Context,
	input AssignStaffInput,
) error {
	// 1. Find the logged-in user's organizer account.
	organizer, err := uc.organizers.GetByUserID(ctx, input.OrganizerUserID)
	if err != nil {
		return ErrOrganizerNotFound
	}

	// 2. Only approved organizers can assign staff.
	if !organizer.CanManageEvents() {
		return ErrUnauthorized
	}

	// 3. Check that the user being assigned exists.
	_, err = uc.users.GetByID(ctx, input.StaffUserID)
	if err != nil {
		return ErrUserNotFound
	}

	// 4. Only these two roles are allowed.
	if input.Role != posdomain.RolePOSOperator &&
		input.Role != posdomain.RoleScanner {
		return ErrInvalidStaffRole
	}

	// 5. Prevent assigning the same user twice to this organizer.
	_, err = uc.staff.GetByUserAndOrganizer(
		ctx,
		input.StaffUserID,
		organizer.ID,
	)

	if err == nil {
		return ErrStaffAlreadyExists
	}

	// 6. Create the staff assignment.
	staff := &posdomain.Staff{
		OrganizerID: organizer.ID,
		UserID:      input.StaffUserID,
		AssignedBy:  input.OrganizerUserID,
		StaffRole:   input.Role,
	}

	if err := staff.Validate(); err != nil {
		return err
	}

	return uc.staff.Create(ctx, staff)
}
