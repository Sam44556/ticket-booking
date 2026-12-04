package payout

import (
	"context"
	"strings"
	"time"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type MarkPayoutPaidUseCase struct {
	users       userdomain.Repository
	payouts     payoutdomain.Repository
	transaction PayoutTransaction
}

func NewMarkPayoutPaidUseCase(
	users userdomain.Repository,
	payouts payoutdomain.Repository,
	transaction PayoutTransaction,
) *MarkPayoutPaidUseCase {
	return &MarkPayoutPaidUseCase{
		users:       users,
		payouts:     payouts,
		transaction: transaction,
	}
}

type MarkPayoutPaidInput struct {
	AdminUserID       string
	PayoutID          string
	ExternalReference string
}

func (uc *MarkPayoutPaidUseCase) Execute(
	ctx context.Context,
	input MarkPayoutPaidInput,
) (*payoutdomain.Payout, error) {

	admin, err := uc.users.GetByID(ctx, input.AdminUserID)
	if err != nil || admin.Role != userdomain.RoleAdmin {
		return nil, ErrUnauthorized
	}

	if strings.TrimSpace(input.ExternalReference) == "" {
		return nil, ErrInvalidPayout
	}

	_, err = uc.payouts.GetPayoutByID(ctx, input.PayoutID)
	if err != nil {
		return nil, ErrPayoutNotFound
	}

	if err := uc.transaction.MarkPayoutPaid(
		ctx,
		input.PayoutID,
		input.ExternalReference,
		time.Now(),
	); err != nil {
		return nil, err
	}

	return uc.payouts.GetPayoutByID(ctx, input.PayoutID)
}
