package pos

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

type RemoveStaffUseCase struct {
	organizers organizerdomain.Repository
	staff      posdomain.Repository
}

func NewRemoveStaffUseCase(
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
) *RemoveStaffUseCase {
	return &RemoveStaffUseCase{
		organizers: organizers,
		staff:      staff,
	}
}

type RemoveStaffInput struct {
	OrganizerUserID string
	StaffUserID     string
}

func (uc *RemoveStaffUseCase) Execute(
	ctx context.Context,
	input RemoveStaffInput,
) error {
	organizer, err := uc.organizers.GetByUserID(ctx, input.OrganizerUserID)
	if err != nil {
		return ErrOrganizerNotFound
	}

	if !organizer.CanManageEvents() {
		return ErrUnauthorized
	}

	if input.OrganizerUserID == input.StaffUserID {
		return ErrCannotRemoveSelf
	}

	staff, err := uc.staff.GetByUserAndOrganizer(
		ctx,
		input.StaffUserID,
		organizer.ID,
	)
	if err != nil {
		return ErrStaffNotFound
	}

	return uc.staff.Delete(ctx, staff.ID)
}
