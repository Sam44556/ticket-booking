package checkin

import "errors"

var (
	ErrCheckInNotFound = errors.New("check-in record not found")

	ErrTicketAlreadyCheckedIn = errors.New(
		"ticket has already been checked in",
	)

	ErrInvalidTicket = errors.New("ticket is invalid")

	ErrUnauthorizedScanner = errors.New(
		"scanner is not authorized for this event",
	)
)
