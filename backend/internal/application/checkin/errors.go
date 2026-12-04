package checkin

import "errors"

var (
	ErrTicketNotFound    = errors.New("ticket not found")
	ErrStaffNotFound     = errors.New("scanner staff not found")
	ErrUnauthorized      = errors.New("you are not authorized to scan tickets")
	ErrTicketAlreadyUsed = errors.New("ticket has already been checked in")
	ErrTicketNotValid    = errors.New("ticket is not valid")
	ErrEventNotFound     = errors.New("event not found")
	ErrCheckInNotFound   = errors.New("check-in record not found")
	ErrCheckInFailed     = errors.New("check-in failed")
)
