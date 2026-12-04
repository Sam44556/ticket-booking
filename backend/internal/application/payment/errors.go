package payment

import "errors"

var (
	ErrBookingNotPayable      = errors.New("booking is not in payable state")
	ErrBookingExpired         = errors.New("booking has expired")
	ErrInvalidPaymentMethod   = errors.New("invalid payment method")
	ErrPaymentNotPending      = errors.New("payment is not in pending state")
	ErrPaymentNotRefundable   = errors.New("payment cannot be refunded")
)
