package payout

import "errors"

var (
	ErrOrganizerNotFound      = errors.New("organizer not found")
	ErrPayoutNotFound         = errors.New("payout not found")
	ErrUnauthorized           = errors.New("you are not authorized")
	ErrInvalidPayout          = errors.New("invalid payout request")
	ErrInsufficientBalance    = errors.New("insufficient available balance")
	ErrPayoutAlreadyProcessed = errors.New("payout has already been processed")
	ErrInvalidPayoutStatus    = errors.New("invalid payout status")
	ErrPayoutFailed           = errors.New("payout operation failed")
)
