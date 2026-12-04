package organizer

import (
	"context"
	"errors"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type GetMyOrganizerUseCase struct {
	organizers organizer.Repository
}

func NewGetMyOrganizerUseCase(
	organizers organizer.Repository,
) *GetMyOrganizerUseCase {
	return &GetMyOrganizerUseCase{
		organizers: organizers,
	}
}

func (uc *GetMyOrganizerUseCase) Execute(
	ctx context.Context,
	userID string,
) (*organizer.Organizer, error) {

	result, err := uc.organizers.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, organizer.ErrOrganizerNotFound) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}

	return result, nil
}
