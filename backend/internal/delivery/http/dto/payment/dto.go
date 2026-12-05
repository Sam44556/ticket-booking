package payment

import "time"

type CreatePaymentRequest struct {
	BookingID      string `json:"booking_id" binding:"required"`
	Method         string `json:"method" binding:"required,oneof=online cash"`
	IdempotencyKey string `json:"idempotency_key" binding:"required,min=8,max=255"`
}

// Used when processing a simulated payment.
type ProcessPaymentRequest struct {
	PaymentID string `json:"payment_id" binding:"required"`
}

// Used when requesting a refund.
type RefundPaymentRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=500"`
}

type PaymentResponse struct {
	ID                string     `json:"id"`
	BookingID         string     `json:"booking_id"`
	Method            string     `json:"method"`
	Status            string     `json:"status"`
	Amount            int64      `json:"amount"`
	Currency          string     `json:"currency"`
	ProviderReference string     `json:"provider_reference,omitempty"`
	ProcessedAt       *time.Time `json:"processed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type ListPaymentsQuery struct {
	Page   int    `form:"page" binding:"omitempty,min=1"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Status string `form:"status"`
	Method string `form:"method"`
}
