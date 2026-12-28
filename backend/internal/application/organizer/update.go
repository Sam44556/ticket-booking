package organizer

import (
	"context"
	"errors"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type UpdateInput struct {
	UserID               string
	OrganizationName     string
	ContactEmail         string
	ContactPhone         string
	Description          string
	Address              string
	VerificationDocument string
}

type UpdateUseCase struct {
	organizers organizer.Repository
}

func NewUpdateUseCase(
	organizers organizer.Repository,
) *UpdateUseCase {
	return &UpdateUseCase{
		organizers: organizers,
	}
}

func (uc *UpdateUseCase) Execute(
	ctx context.Context,
	input UpdateInput,
) (*organizer.Organizer, error) {

	// 1. Find the organizer belonging to this user.
	existing, err := uc.organizers.GetByUserID(ctx, input.UserID)
	if err != nil {
		if errors.Is(err, organizer.ErrOrganizerNotFound) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}

	// 2. Update the editable information.
	existing.OrganizationName = input.OrganizationName
	existing.ContactEmail = input.ContactEmail
	existing.ContactPhone = input.ContactPhone
	existing.Description = input.Description
	existing.Address = input.Address
	if input.VerificationDocument != "" {
		existing.VerificationDocument = input.VerificationDocument
	}
	existing.UpdatedAt = time.Now()

	// 3. Validate the updated information.
	if err := existing.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 4. Save the changes.
	if err := uc.organizers.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}
