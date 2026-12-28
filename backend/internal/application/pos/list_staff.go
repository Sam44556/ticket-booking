package pos

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type ListStaffUseCase struct {
	organizers organizerdomain.Repository
	staff      posdomain.Repository
	users      userdomain.Repository
}

func NewListStaffUseCase(
	organizers organizerdomain.Repository,
	staff posdomain.Repository,
	users userdomain.Repository,
) *ListStaffUseCase {
	return &ListStaffUseCase{
		organizers: organizers,
		staff:      staff,
		users:      users,
	}
}

func (uc *ListStaffUseCase) Execute(
	ctx context.Context,
	organizerUserID string,
) ([]*StaffMemberDetails, error) {
	organizer, err := uc.organizers.GetByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}

	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	members, err := uc.staff.GetByOrganizerID(ctx, organizer.ID)
	if err != nil {
		return nil, err
	}

	results := make([]*StaffMemberDetails, 0, len(members))
	for _, member := range members {
		detail := &StaffMemberDetails{Staff: member}
		if uc.users != nil {
			if staffUser, userErr := uc.users.GetByID(ctx, member.UserID); userErr == nil && staffUser != nil {
				detail.FullName = staffUser.FullName
				detail.Email = staffUser.Email
				detail.Phone = staffUser.Phone
			}
		}
		results = append(results, detail)
	}

	return results, nil
}
