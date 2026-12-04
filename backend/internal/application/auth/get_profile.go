package auth

import (
	"context"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type GetProfileUseCase struct {
	users user.Repository
}

func NewGetProfileUseCase(users user.Repository) *GetProfileUseCase {
	return &GetProfileUseCase{
		users: users,
	}
}

func (uc *GetProfileUseCase) Execute(ctx context.Context, userID string) (*user.User, error) {
	return uc.users.GetByID(ctx, userID)
}
