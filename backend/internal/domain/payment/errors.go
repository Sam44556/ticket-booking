package payment

import "errors"

var (
	ErrBookingIDRequired         = errors.New("booking ID is required")
	ErrInvalidPaymentMethod      = errors.New("invalid payment method")
	ErrInvalidPaymentStatus      = errors.New("invalid payment status")
	ErrInvalidPaymentAmount      = errors.New("payment amount must be greater than zero")
	ErrPOSOperatorRequired       = errors.New("POS operator is required")
	ErrProviderReferenceRequired = errors.New("provider reference is required")
	ErrPaymentNotFound           = errors.New("payment not found")
	ErrPaymentAlreadyExists      = errors.New("successful payment already exists for this booking")
	ErrPaymentCannotBeSucceeded  = errors.New("payment cannot be marked as succeeded")
	ErrPaymentCannotBeFailed     = errors.New("payment cannot be marked as failed")
	ErrPaymentCannotBeRefunded   = errors.New("payment cannot be refunded")
	ErrIdempotencyKeyRequired    = errors.New("idempotency key is required")
	ErrBookingAlreadyPaid        = errors.New("booking has already been paid")
)
