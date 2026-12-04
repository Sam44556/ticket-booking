package payout

import "errors"

var (
	ErrPayoutNotFound = errors.New("payout not found")

	ErrBalanceNotFound = errors.New("organizer balance not found")

	ErrInsufficientBalance = errors.New("insufficient available balance")

	ErrInvalidPayoutStatus = errors.New("invalid payout status")

	ErrUnauthorizedPayoutAction = errors.New(
		"user is not authorized to perform this payout action",
	)

	ErrDuplicateBalanceTransaction = errors.New(
		"balance transaction already exists",
	)
)
