package payout

import (
	"context"
	"time"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
)

type PayoutTransaction interface {
	RequestPayout(
		ctx context.Context,
		payout *payoutdomain.Payout,
		now time.Time,
	) error

	ApprovePayout(
		ctx context.Context,
		payoutID string,
		adminUserID string,
		now time.Time,
	) error

	RejectPayout(
		ctx context.Context,
		payoutID string,
		adminUserID string,
		adminNote string,
		now time.Time,
	) error

	MarkPayoutPaid(
		ctx context.Context,
		payoutID string,
		externalReference string,
		now time.Time,
	) error

	MarkPayoutFailed(
		ctx context.Context,
		payoutID string,
		adminNote string,
		now time.Time,
	) error
}
