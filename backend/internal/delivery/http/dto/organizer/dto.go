package organizer

import "time"

type RegisterOrganizerRequest struct {
	OrganizationName     string `json:"organization_name" binding:"required,min=2,max=150"`
	ContactEmail         string `json:"contact_email" binding:"required,email"`
	ContactPhone         string `json:"contact_phone" binding:"required,min=7,max=20"`
	Description          string `json:"description" binding:"omitempty,max=1000"`
	Address              string `json:"address" binding:"omitempty,max=500"`
	VerificationDocument string `json:"verification_document" binding:"required"`
}

type UpdateOrganizerRequest struct {
	OrganizationName     string `json:"organization_name" binding:"required,min=2,max=150"`
	ContactEmail         string `json:"contact_email" binding:"required,email"`
	ContactPhone         string `json:"contact_phone" binding:"required,min=7,max=20"`
	Description          string `json:"description" binding:"omitempty,max=1000"`
	Address              string `json:"address" binding:"omitempty,max=500"`
	VerificationDocument string `json:"verification_document" binding:"omitempty"`
}

type OrganizerResponse struct {
	ID                   string    `json:"id"`
	UserID               string    `json:"user_id"`
	OrganizationName     string    `json:"organization_name"`
	ContactEmail         string    `json:"contact_email"`
	ContactPhone         string    `json:"contact_phone"`
	Description          string    `json:"description"`
	Address              string    `json:"address"`
	VerificationDocument string    `json:"verification_document,omitempty"`
	VerificationStatus   string    `json:"verification_status"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Admin uses this to approve or reject an organizer.
type ReviewOrganizerRequest struct {
	Reason string `json:"reason" binding:"omitempty,max=500"`
}
