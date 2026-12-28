package pos

import "time"

// Assign an existing user or create a new POS operator / scanner account for an organizer.
type AssignStaffRequest struct {
	UserID   string `json:"user_id"`
	FullName string `json:"full_name" binding:"omitempty,min=2,max=100"`
	Email    string `json:"email" binding:"omitempty,email,max=255"`
	Phone    string `json:"phone" binding:"omitempty,min=7,max=20"`
	Password string `json:"password" binding:"omitempty,min=8,max=72"`
	Role     string `json:"role" binding:"required,oneof=pos_operator scanner"`
}

type UpdateStaffRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=pos_operator scanner"`
}

type StaffResponse struct {
	ID          string    `json:"id"`
	OrganizerID string    `json:"organizer_id"`
	UserID      string    `json:"user_id"`
	FullName    string    `json:"full_name,omitempty"`
	Email       string    `json:"email,omitempty"`
	Phone       string    `json:"phone,omitempty"`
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
	BuyerName      string                `json:"buyer_name" binding:"omitempty,min=2,max=100"`
	BuyerEmail     string                `json:"buyer_email" binding:"omitempty,email"`
	BuyerPhone     string                `json:"buyer_phone" binding:"omitempty,min=7,max=20"`
	PaymentMethod  string                `json:"payment_method" binding:"omitempty,oneof=cash card"`
	Items          []CashSaleItemRequest `json:"items" binding:"required,min=1,dive"`
	IdempotencyKey string                `json:"idempotency_key" binding:"omitempty,min=8,max=255"`
}

// Response after a successful cash sale.
type IssuedTicketResponse struct {
	ID         string `json:"id"`
	TicketCode string `json:"ticket_code"`
	QRCode     string `json:"qr_code"`
	TicketName string `json:"ticket_name,omitempty"`
}

type CashSaleResponse struct {
	BookingID        string                 `json:"booking_id"`
	BookingReference string                 `json:"booking_reference"`
	PaymentID        string                 `json:"payment_id"`
	PaymentReference string                 `json:"payment_reference"`
	TotalAmount      int64                  `json:"total_amount"`
	Currency         string                 `json:"currency"`
	Tickets          []string               `json:"tickets"`
	IssuedTickets    []IssuedTicketResponse `json:"issued_tickets"`
}

type SaleItemSummaryResponse struct {
	TicketTypeID string `json:"ticket_type_id"`
	TicketName   string `json:"ticket_name"`
	Quantity     int    `json:"quantity"`
	UnitPrice    int64  `json:"unit_price"`
	Subtotal     int64  `json:"subtotal"`
}

type POSSaleResponse struct {
	ID               string                    `json:"id"`
	BookingReference string                    `json:"booking_reference"`
	EventID          string                    `json:"event_id"`
	EventTitle       string                    `json:"event_title"`
	OperatorID       string                    `json:"operator_id"`
	BuyerName        string                    `json:"buyer_name"`
	TotalAmount      int64                     `json:"total_amount"`
	Currency         string                    `json:"currency"`
	PaymentMethod    string                    `json:"payment_method"`
	Status           string                    `json:"status"`
	Items            []SaleItemSummaryResponse `json:"items"`
	CreatedAt        time.Time                 `json:"created_at"`
}
