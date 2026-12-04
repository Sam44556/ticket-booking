package booking

import "errors"

var (
	ErrEventNotFound           = errors.New("event not found")
	ErrTicketTypeNotFound      = errors.New("ticket type not found")
	ErrBookingNotFound         = errors.New("booking not found")
	ErrUnauthorized            = errors.New("you are not authorized to access this booking")
	ErrEventNotAvailable       = errors.New("event is not available for booking")
	ErrTicketNotAvailable      = errors.New("ticket type is not available")
	ErrInsufficientTickets     = errors.New("not enough tickets available")
	ErrInvalidInput            = errors.New("invalid booking information")
	ErrBookingAlreadyProcessed = errors.New("booking has already been processed")
	ErrIdempotencyKeyRequired  = errors.New("idempotency key is required")
)
