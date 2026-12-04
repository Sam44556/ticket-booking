package checkin

import "errors"

var (
	ErrCheckInNotFound   = errors.New("check-in not found")
	ErrTicketNotFound    = errors.New("ticket not found")
	ErrTicketNotValid    = errors.New("ticket is not valid")
	ErrTicketAlreadyUsed = errors.New("ticket has already been used")
	ErrDuplicateCheckIn  = errors.New("ticket already has a check-in record")
)
