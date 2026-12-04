package payout

import "errors"

var (
	ErrPayoutNotFound      = errors.New("payout not found")
	ErrBalanceNotFound     = errors.New("organizer balance not found")
	ErrInsufficientBalance = errors.New("insufficient available balance")
	ErrInvalidPayoutStatus = errors.New("invalid payout status")
	ErrDuplicatePayout     = errors.New("duplicate payout")
)
