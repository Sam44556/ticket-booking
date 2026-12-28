package auth

import (
	"context"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	FullName string
	Email    string
	Phone    string
	Password string
	Role     string
}

type RegisterUseCase struct {
	users user.Repository
}

func NewRegisterUseCase(users user.Repository) *RegisterUseCase {
	return &RegisterUseCase{
		users: users,
	}
}

func (uc *RegisterUseCase) Execute(
	ctx context.Context,
	input RegisterInput,
) (*user.User, error) {

	// Check whether email already exists.
	exists, err := uc.users.ExistsByEmail(ctx, input.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, user.ErrUserAlreadyExists
	}

	// Hash the password.
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	role := user.RoleCustomer
	isActive := true
	if input.Role == string(user.RoleOrganizer) {
		role = user.RoleOrganizer
		isActive = false
	}

	// Create domain user.
	now := time.Now()
	newUser := &user.User{
		ID:           uuid.New().String(),
		FullName:     input.FullName,
		Email:        input.Email,
		Phone:        input.Phone,
		PasswordHash: string(hashedPassword),
		Role:         role,
		IsActive:     isActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// Apply domain validation.
	if err := newUser.Validate(); err != nil {
		return nil, err
	}

	// Save user in database through repository.
	if err := uc.users.Create(ctx, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}
