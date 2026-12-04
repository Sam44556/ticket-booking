package payout

import (
	"context"
	"time"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type ApprovePayoutUseCase struct {
	users       userdomain.Repository
	payouts     payoutdomain.Repository
	transaction PayoutTransaction
}

func NewApprovePayoutUseCase(
	users userdomain.Repository,
	payouts payoutdomain.Repository,
	transaction PayoutTransaction,
) *ApprovePayoutUseCase {
	return &ApprovePayoutUseCase{
		users:       users,
		payouts:     payouts,
		transaction: transaction,
	}
}

func (uc *ApprovePayoutUseCase) Execute(
	ctx context.Context,
	adminUserID string,
	payoutID string,
) (*payoutdomain.Payout, error) {

	// 1. Verify the user is an admin.
	admin, err := uc.users.GetByID(ctx, adminUserID)
	if err != nil || admin.Role != userdomain.RoleAdmin {
		return nil, ErrUnauthorized
	}

	// 2. Check that the payout exists.
	_, err = uc.payouts.GetPayoutByID(ctx, payoutID)
	if err != nil {
		return nil, ErrPayoutNotFound
	}

	// 3. Approve it inside a database transaction.
	if err := uc.transaction.ApprovePayout(
		ctx,
		payoutID,
		adminUserID,
		time.Now(),
	); err != nil {
		return nil, err
	}

	// 4. Return the updated payout.
	return uc.payouts.GetPayoutByID(ctx, payoutID)
}
