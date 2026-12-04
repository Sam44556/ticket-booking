package pos

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

type ListStaffUseCase struct {
	organizers organizerdomain.Repository
	staff      posdomain.Repository
}

func NewListStaffUseCase(
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
) *ListStaffUseCase {
	return &ListStaffUseCase{
		organizers: organizers,
		staff:      staff,
	}
}

func (uc *ListStaffUseCase) Execute(
	ctx context.Context,
	organizerUserID string,
) ([]*posdomain.Staff, error) {
	organizer, err := uc.organizers.GetByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}

	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	return uc.staff.GetByOrganizerID(ctx, organizer.ID)
}
