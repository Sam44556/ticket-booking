package pos

import "time"

// Assign a POS operator or scanner to an organizer.
type AssignStaffRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required,oneof=pos_operator scanner"`
}

type UpdateStaffRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=pos_operator scanner"`
}

type StaffResponse struct {
	ID          string    `json:"id"`
	OrganizerID string    `json:"organizer_id"`
	UserID      string    `json:"user_id"`
	AssignedBy  string    `json:"assigned_by"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

// A POS operator sends this when selling tickets for cash.
type CashSaleItemRequest struct {
	TicketTypeID string `json:"ticket_type_id" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required,gt=0"`
}

type CashSaleRequest struct {
	EventID        string                `json:"event_id" binding:"required"`
	BuyerName      string                `json:"buyer_name" binding:"required,min=2,max=100"`
	BuyerEmail     string                `json:"buyer_email" binding:"required,email"`
	BuyerPhone     string                `json:"buyer_phone" binding:"required,min=7,max=20"`
	Items          []CashSaleItemRequest `json:"items" binding:"required,min=1,dive"`
	IdempotencyKey string                `json:"idempotency_key" binding:"required,min=8,max=255"`
}

// Response after a successful cash sale.
type CashSaleResponse struct {
	BookingID        string   `json:"booking_id"`
	BookingReference string   `json:"booking_reference"`
	PaymentID        string   `json:"payment_id"`
	PaymentReference string   `json:"payment_reference"`
	TotalAmount      int64    `json:"total_amount"`
	Currency         string   `json:"currency"`
	Tickets          []string `json:"tickets"`
}
