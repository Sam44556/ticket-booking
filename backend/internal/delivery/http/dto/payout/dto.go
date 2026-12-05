package payout

import "time"

type RequestPayoutRequest struct {
	Amount             int64          `json:"amount" binding:"required,gt=0"`
	Currency           string         `json:"currency" binding:"required,len=3"`
	Method             string         `json:"method" binding:"required,oneof=bank_transfer mobile_money other"`
	DestinationDetails map[string]any `json:"destination_details" binding:"required"`
}

type ReviewPayoutRequest struct {
	AdminNote string `json:"admin_note" binding:"omitempty,max=1000"`
}

type MarkPayoutPaidRequest struct {
	ExternalReference string `json:"external_reference" binding:"required,min=2,max=255"`
	AdminNote         string `json:"admin_note" binding:"omitempty,max=1000"`
}

type MarkPayoutFailedRequest struct {
	AdminNote string `json:"admin_note" binding:"required,min=3,max=1000"`
}

type PayoutResponse struct {
	ID                 string         `json:"id"`
	PayoutReference    string         `json:"payout_reference"`
	OrganizerID        string         `json:"organizer_id"`
	BalanceID          string         `json:"balance_id"`
	RequestedBy        string         `json:"requested_by"`
	ReviewedBy         *string        `json:"reviewed_by,omitempty"`
	Amount             int64          `json:"amount"`
	Currency           string         `json:"currency"`
	Method             string         `json:"method"`
	DestinationDetails map[string]any `json:"destination_details"`
	Status             string         `json:"status"`
	AdminNote          string         `json:"admin_note,omitempty"`
	ExternalReference  string         `json:"external_reference,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

type BalanceResponse struct {
	ID                  string    `json:"id"`
	OrganizerID         string    `json:"organizer_id"`
	Currency            string    `json:"currency"`
	AvailableAmount     int64     `json:"available_amount"`
	PendingPayoutAmount int64     `json:"pending_payout_amount"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ListPayoutsQuery struct {
	Page   int    `form:"page" binding:"omitempty,min=1"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Status string `form:"status"`
}
