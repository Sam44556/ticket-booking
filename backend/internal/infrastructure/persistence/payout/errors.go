package payout

import payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"

var (
	ErrPayoutNotFound      = payoutdomain.ErrPayoutNotFound
	ErrBalanceNotFound     = payoutdomain.ErrBalanceNotFound
	ErrInsufficientBalance = payoutdomain.ErrInsufficientBalance
	ErrInvalidPayoutStatus = payoutdomain.ErrInvalidPayoutStatus
	ErrDuplicatePayout     = payoutdomain.ErrPayoutAlreadyExists
)
