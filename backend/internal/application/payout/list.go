package payout

import (
	"context"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
)

type ListPayoutsUseCase struct {
	organizers organizerdomain.Repository
	payouts    payoutdomain.Repository
}

func NewListPayoutsUseCase(
	organizers organizerdomain.Repository,
	payouts payoutdomain.Repository,
) *ListPayoutsUseCase {
	return &ListPayoutsUseCase{
		organizers: organizers,
		payouts:    payouts,
	}
}

func (uc *ListPayoutsUseCase) Execute(
	ctx context.Context,
	organizerUserID string,
) ([]payoutdomain.Payout, error) {

	organizer, err := uc.organizers.GetByUserID(ctx, organizerUserID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}
	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	return uc.payouts.GetPayoutsByOrganizerID(ctx, organizer.ID)
}
