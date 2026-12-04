package ticket

import "errors"

var (
	ErrEventNotFound          = errors.New("event not found")
	ErrTicketTypeNotFound     = errors.New("ticket type not found")
	ErrUnauthorized           = errors.New("you are not authorized to manage this ticket type")
	ErrOrganizerNotApproved   = errors.New("organizer is not approved")
	ErrInvalidInput           = errors.New("invalid ticket type information")
	ErrCannotDeleteTicketType = errors.New("ticket type cannot be deleted because tickets have been sold or reserved")
)
