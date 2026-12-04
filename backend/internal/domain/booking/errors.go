package booking

import "errors"

var (
	ErrEventIDRequired          = errors.New("event ID is required")
	ErrBuyerNameRequired        = errors.New("buyer name is required")
	ErrBuyerEmailRequired       = errors.New("buyer email is required")
	ErrBuyerPhoneRequired       = errors.New("buyer phone is required")
	ErrInvalidSalesChannel      = errors.New("invalid booking sales channel")
	ErrPOSOperatorRequired      = errors.New("POS operator is required")
	ErrBookingItemsRequired     = errors.New("booking must contain at least one item")
	ErrInvalidBookingAmount     = errors.New("invalid booking amount")
	ErrInvalidBookingStatus     = errors.New("invalid booking status")
	ErrBookingCannotBeConfirmed = errors.New("booking cannot be confirmed")
	ErrBookingCannotBeCancelled = errors.New("booking cannot be cancelled")
	ErrBookingCannotBeExpired   = errors.New("booking cannot be expired")
	ErrBookingNotExpired        = errors.New("booking has not expired")
	ErrBookingNotFound          = errors.New("booking not found")
	ErrBookingAlreadyExists     = errors.New("booking already exists")
	ErrIdempotencyKeyRequired   = errors.New("idempotency key is required")
	ErrTicketTypeIDRequired     = errors.New("ticket type ID is required")
	ErrInvalidItemQuantity      = errors.New("booking item quantity must be greater than zero")
	ErrInvalidItemPrice         = errors.New("booking item price cannot be negative")
	ErrInvalidItemSubtotal      = errors.New("booking item subtotal is incorrect")
)
