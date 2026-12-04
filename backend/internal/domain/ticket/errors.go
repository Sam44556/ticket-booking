package ticket

import "errors"

var (
	ErrEventIDRequired              = errors.New("event ID is required")
	ErrTicketNameRequired           = errors.New("ticket name is required")
	ErrInvalidTicketType            = errors.New("invalid ticket type")
	ErrInvalidPrice                 = errors.New("ticket price cannot be negative")
	ErrInvalidQuantity              = errors.New("invalid ticket quantity")
	ErrInsufficientInventory        = errors.New("insufficient ticket inventory")
	ErrInvalidMaxPerOrder           = errors.New("maximum per order must be greater than zero")
	ErrInvalidSalesPeriod           = errors.New("invalid ticket sales period")
	ErrTicketTypeInactive           = errors.New("ticket type is inactive")
	ErrExceedsMaxPerOrder           = errors.New("requested quantity exceeds maximum per order")
	ErrSalesPeriodClosed            = errors.New("ticket sales are not currently open")
	ErrInsufficientReservedQuantity = errors.New("insufficient reserved ticket quantity")
	ErrTicketTypeNotFound           = errors.New("ticket type not found")
)
