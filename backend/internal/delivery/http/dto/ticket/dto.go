package ticket

import "time"

// Frontend sends this when creating a ticket type.
type CreateTicketTypeRequest struct {
	Name          string     `json:"name" binding:"required,min=2,max=100"`
	Type          string     `json:"type" binding:"omitempty,oneof=regular vip early_bird other"`
	Description   string     `json:"description" binding:"omitempty,max=1000"`
	Price         int64      `json:"price" binding:"gte=0"`
	Currency      string     `json:"currency" binding:"omitempty,len=3"`
	QuantityTotal int        `json:"quantity_total" binding:"required,gt=0"`
	MaxPerOrder   int        `json:"max_per_order" binding:"omitempty,gt=0"`
	SalesStartsAt *time.Time `json:"sales_starts_at"`
	SalesEndsAt   *time.Time `json:"sales_ends_at"`
}

type UpdateTicketTypeRequest struct {
	Name          string     `json:"name" binding:"required,min=2,max=100"`
	Type          string     `json:"type" binding:"omitempty,oneof=regular vip early_bird other"`
	Description   string     `json:"description" binding:"omitempty,max=1000"`
	Price         int64      `json:"price" binding:"gte=0"`
	Currency      string     `json:"currency" binding:"omitempty,len=3"`
	QuantityTotal int        `json:"quantity_total" binding:"required,gt=0"`
	MaxPerOrder   int        `json:"max_per_order" binding:"omitempty,gt=0"`
	SalesStartsAt *time.Time `json:"sales_starts_at"`
	SalesEndsAt   *time.Time `json:"sales_ends_at"`
	IsActive      bool       `json:"is_active"`
}

// Response for a ticket type.
type TicketTypeResponse struct {
	ID               string     `json:"id"`
	EventID          string     `json:"event_id"`
	Name             string     `json:"name"`
	Type             string     `json:"type"`
	Description      string     `json:"description"`
	Price            int64      `json:"price"`
	Currency         string     `json:"currency"`
	QuantityTotal    int        `json:"quantity_total"`
	QuantitySold     int        `json:"quantity_sold"`
	QuantityReserved int        `json:"quantity_reserved"`
	Available        int        `json:"available"`
	MaxPerOrder      int        `json:"max_per_order"`
	SalesStartsAt    *time.Time `json:"sales_starts_at,omitempty"`
	SalesEndsAt      *time.Time `json:"sales_ends_at,omitempty"`
	IsActive         bool       `json:"is_active"`
}

// Response for an individual QR-issued ticket.
type IssuedTicketResponse struct {
	ID            string     `json:"id"`
	BookingID     string     `json:"booking_id"`
	BookingItemID string     `json:"booking_item_id"`
	EventID       string     `json:"event_id"`
	TicketTypeID  string     `json:"ticket_type_id"`
	QRCode        string     `json:"qr_code"`
	Status        string     `json:"status"`
	IssuedAt      time.Time  `json:"issued_at"`
	UsedAt        *time.Time `json:"used_at,omitempty"`
}
