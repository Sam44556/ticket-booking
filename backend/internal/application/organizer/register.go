package organizer

import (
	"context"
	"errors"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"github.com/google/uuid"
)

type RegisterInput struct {
	UserID               string
	OrganizationName     string
	ContactEmail         string
	ContactPhone         string
	Description          string
	Address              string
	VerificationDocument string
}

type RegisterUseCase struct {
	organizers organizer.Repository
	users      user.Repository
}

func NewRegisterUseCase(
	organizers organizer.Repository,
	users user.Repository,
) *RegisterUseCase {
	return &RegisterUseCase{
		organizers: organizers,
		users:      users,
	}
}

func (uc *RegisterUseCase) Execute(
	ctx context.Context,
	input RegisterInput,
) (*organizer.Organizer, error) {

	// 1. Check that the user exists.
	_, err := uc.users.GetByID(ctx, input.UserID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 2. Check whether this user already has an organizer account.
	existing, err := uc.organizers.GetByUserID(ctx, input.UserID)

	if err == nil && existing != nil {
		return nil, ErrOrganizerAlreadyExists
	}

	if err != nil && !errors.Is(err, organizer.ErrOrganizerNotFound) {
		return nil, err
	}

	// 3. Create the organizer.
	now := time.Now()
	newOrganizer := &organizer.Organizer{
		ID:                   uuid.New().String(),
		UserID:               input.UserID,
		OrganizationName:     input.OrganizationName,
		ContactEmail:         input.ContactEmail,
		ContactPhone:         input.ContactPhone,
		Description:          input.Description,
		Address:              input.Address,
		VerificationDocument: input.VerificationDocument,
		VerificationStatus:   organizer.StatusPending,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	// 4. Validate organizer information.
	if err := newOrganizer.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 5. Save organizer in the database.
	if err := uc.organizers.Create(ctx, newOrganizer); err != nil {
		return nil, err
	}

	return newOrganizer, nil
}
