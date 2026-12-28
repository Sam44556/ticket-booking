package checkin

import (
	"errors"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

var (
	ErrTicketNotFound    = errors.New("ticket not found")
	ErrStaffNotFound     = errors.New("scanner staff not found")
	ErrUnauthorized      = errors.New("you are not authorized to scan tickets")
	ErrTicketAlreadyUsed = checkindomain.ErrTicketAlreadyCheckedIn
	ErrTicketNotValid    = checkindomain.ErrInvalidTicket
	ErrEventNotFound     = errors.New("event not found")
	ErrCheckInNotFound   = checkindomain.ErrCheckInNotFound
	ErrCheckInFailed     = errors.New("check-in failed")
)
