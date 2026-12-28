package checkin

import (
	"errors"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

var (
	ErrCheckInNotFound   = checkindomain.ErrCheckInNotFound
	ErrTicketNotFound    = errors.New("ticket not found")
	ErrTicketNotValid    = checkindomain.ErrInvalidTicket
	ErrTicketAlreadyUsed = checkindomain.ErrTicketAlreadyCheckedIn
	ErrDuplicateCheckIn  = checkindomain.ErrTicketAlreadyCheckedIn
)
