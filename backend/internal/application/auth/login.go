package auth

import (
	"context"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"golang.org/x/crypto/bcrypt"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	User  *user.User
	Token string
}

type LoginUseCase struct {
	users  user.Repository
	tokens TokenGenerator
}

func NewLoginUseCase(
	users user.Repository,
	tokens TokenGenerator,
) *LoginUseCase {
	return &LoginUseCase{
		users:  users,
		tokens: tokens,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*LoginOutput, error) {

	// Find user using email.
	existingUser, err := uc.users.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, user.ErrUserNotFound
	}

	// Check account status. Pending organizers (is_active = false) can sign in to view
	// their approval status, while all organizer actions remain gated until approval.
	if !existingUser.IsActive && existingUser.Role != user.RoleOrganizer {
		return nil, user.ErrUserInactive
	}

	// Compare password with stored hash.
	err = bcrypt.CompareHashAndPassword(
		[]byte(existingUser.PasswordHash),
		[]byte(input.Password),
	)

	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Generate JWT.
	token, err := uc.tokens.Generate(
		existingUser.ID,
		string(existingUser.Role),
	)
	if err != nil {
		return nil, err
	}

	return &LoginOutput{
		User:  existingUser,
		Token: token,
	}, nil
}
