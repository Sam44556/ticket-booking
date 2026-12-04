package payout

import (
	"context"
	"strings"
	"time"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type MarkPayoutFailedUseCase struct {
	users       userdomain.Repository
	payouts     payoutdomain.Repository
	transaction PayoutTransaction
}

func NewMarkPayoutFailedUseCase(
	users userdomain.Repository,
	payouts payoutdomain.Repository,
	transaction PayoutTransaction,
) *MarkPayoutFailedUseCase {
	return &MarkPayoutFailedUseCase{
		users:       users,
		payouts:     payouts,
		transaction: transaction,
	}
}

type MarkPayoutFailedInput struct {
	AdminUserID string
	PayoutID    string
	AdminNote   string
}

func (uc *MarkPayoutFailedUseCase) Execute(
	ctx context.Context,
	input MarkPayoutFailedInput,
) (*payoutdomain.Payout, error) {

	admin, err := uc.users.GetByID(ctx, input.AdminUserID)
	if err != nil || admin.Role != userdomain.RoleAdmin {
		return nil, ErrUnauthorized
	}

	if strings.TrimSpace(input.AdminNote) == "" {
		return nil, ErrInvalidPayout
	}

	_, err = uc.payouts.GetPayoutByID(ctx, input.PayoutID)
	if err != nil {
		return nil, ErrPayoutNotFound
	}

	if err := uc.transaction.MarkPayoutFailed(
		ctx,
		input.PayoutID,
		input.AdminNote,
		time.Now(),
	); err != nil {
		return nil, err
	}

	return uc.payouts.GetPayoutByID(ctx, input.PayoutID)
}
