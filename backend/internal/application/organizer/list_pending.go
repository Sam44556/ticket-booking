package organizer

import (
	"context"
	"errors"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type PendingOrganizerRepository interface {
	ListByVerificationStatus(context.Context, organizerdomain.VerificationStatus) ([]*organizerdomain.Organizer, error)
}

type ListPendingUseCase struct {
	organizers PendingOrganizerRepository
	users      userdomain.Repository
}

func NewListPendingUseCase(organizers PendingOrganizerRepository, users userdomain.Repository) *ListPendingUseCase {
	return &ListPendingUseCase{organizers: organizers, users: users}
}

func (uc *ListPendingUseCase) Execute(ctx context.Context, adminID string) ([]*organizerdomain.Organizer, error) {
	admin, err := uc.users.GetByID(ctx, adminID)
	if err != nil {
		if errors.Is(err, userdomain.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if admin.Role != userdomain.RoleAdmin {
		return nil, ErrUnauthorized
	}

	return uc.organizers.ListByVerificationStatus(ctx, organizerdomain.StatusPending)
}
