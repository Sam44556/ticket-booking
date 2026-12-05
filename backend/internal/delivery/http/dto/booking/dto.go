package booking

import "time"

type BookingItemRequest struct {
	TicketTypeID string `json:"ticket_type_id" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required,gt=0"`
}

type CreateBookingRequest struct {
	EventID        string               `json:"event_id" binding:"required"`
	BuyerName      string               `json:"buyer_name" binding:"required,min=2,max=100"`
	BuyerEmail     string               `json:"buyer_email" binding:"required,email"`
	BuyerPhone     string               `json:"buyer_phone" binding:"required,min=7,max=20"`
	Items          []BookingItemRequest `json:"items" binding:"required,min=1,dive"`
	IdempotencyKey string               `json:"idempotency_key" binding:"required,min=8,max=255"`
}

type BookingItemResponse struct {
	ID           string `json:"id"`
	TicketTypeID string `json:"ticket_type_id"`
	TicketName   string `json:"ticket_name"`
	Quantity     int    `json:"quantity"`
	UnitPrice    int64  `json:"unit_price"`
	Subtotal     int64  `json:"subtotal"`
}

type BookingResponse struct {
	ID               string                `json:"id"`
	BookingReference string                `json:"booking_reference"`
	EventID          string                `json:"event_id"`
	CustomerUserID   *string               `json:"customer_user_id,omitempty"`
	BuyerName        string                `json:"buyer_name"`
	BuyerEmail       string                `json:"buyer_email"`
	BuyerPhone       string                `json:"buyer_phone"`
	SalesChannel     string                `json:"sales_channel"`
	TotalAmount      int64                 `json:"total_amount"`
	Currency         string                `json:"currency"`
	Status           string                `json:"status"`
	Items            []BookingItemResponse `json:"items"`
	ExpiresAt        *time.Time            `json:"expires_at,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
}

type ListBookingsQuery struct {
	Page   int    `form:"page" binding:"omitempty,min=1"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Status string `form:"status"`
}

// Customer sends this to cancel a booking.
type CancelBookingRequest struct {
	Reason string `json:"reason" binding:"omitempty,max=500"`
}
