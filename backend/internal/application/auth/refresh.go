package auth

import (
	"context"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type RefreshTokenUseCase struct {
	users  user.Repository
	tokens TokenGenerator
}

func NewRefreshTokenUseCase(users user.Repository, tokens TokenGenerator) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{users: users, tokens: tokens}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, userID string) (*LoginOutput, error) {
	currentUser, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !currentUser.IsActive {
		return nil, user.ErrUserInactive
	}

	token, err := uc.tokens.Generate(currentUser.ID, string(currentUser.Role))
	if err != nil {
		return nil, err
	}

	return &LoginOutput{User: currentUser, Token: token}, nil
}
