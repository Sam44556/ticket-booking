package checkin

import "time"

// Scanner sends the QR code to the backend.
type ScanTicketRequest struct {
	QRCode string `json:"qr_code" binding:"required"`
	Notes  string `json:"notes" binding:"omitempty,max=500"`
}

type CheckInResponse struct {
	ID            string    `json:"id"`
	TicketID      string    `json:"ticket_id"`
	ScannerUserID string    `json:"scanner_user_id"`
	CheckedInAt   time.Time `json:"checked_in_at"`
	Notes         string    `json:"notes,omitempty"`
}

type ListCheckInsQuery struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	Limit    int    `form:"limit" binding:"omitempty,min=1,max=100"`
	EventID  string `form:"event_id"`
	TicketID string `form:"ticket_id"`
}
