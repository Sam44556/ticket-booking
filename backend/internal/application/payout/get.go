package payout

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
)

type GetPayoutUseCase struct {
	organizers organizerdomain.Repository
	payouts    payoutdomain.Repository
}

func NewGetPayoutUseCase(
	organizers organizerdomain.Repository,
	payouts payoutdomain.Repository,
) *GetPayoutUseCase {
	return &GetPayoutUseCase{
		organizers: organizers,
		payouts:    payouts,
	}
}

func (uc *GetPayoutUseCase) Execute(
	ctx context.Context,
	organizerUserID string,
	payoutID string,
) (*payoutdomain.Payout, error) {

	organizer, err := uc.organizers.GetByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}
	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	result, err := uc.payouts.GetPayoutByID(ctx, payoutID)
	if err != nil {
		return nil, ErrPayoutNotFound
	}

	// A user must not see another organizer's payout.
	if result.OrganizerID != organizer.ID {
		return nil, ErrUnauthorized
	}

	return result, nil
}
