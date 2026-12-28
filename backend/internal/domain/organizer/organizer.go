package organizer

import "time"

type VerificationStatus string

const (
	StatusPending  VerificationStatus = "pending"
	StatusApproved VerificationStatus = "approved"
	StatusRejected VerificationStatus = "rejected"
)

type Organizer struct {
	ID                   string
	UserID               string
	OrganizationName     string
	ContactEmail         string
	ContactPhone         string
	Description          string
	Address              string
	VerificationDocument string
	VerificationStatus   VerificationStatus
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (o *Organizer) Validate() error {
	if o.UserID == "" {
		return ErrUserIDRequired
	}

	if o.OrganizationName == "" {
		return ErrOrganizationNameRequired
	}

	if o.ContactEmail == "" {
		return ErrContactEmailRequired
	}

	if o.VerificationStatus != StatusPending &&
		o.VerificationStatus != StatusApproved &&
		o.VerificationStatus != StatusRejected {
		return ErrInvalidVerificationStatus
	}

	return nil
}

func (o *Organizer) Approve() error {
	if o.VerificationStatus != StatusPending {
		return ErrOrganizerAlreadyReviewed
	}

	o.VerificationStatus = StatusApproved
	return nil
}

func (o *Organizer) Reject() error {
	if o.VerificationStatus != StatusPending {
		return ErrOrganizerAlreadyReviewed
	}

	o.VerificationStatus = StatusRejected
	return nil
}

func (o *Organizer) CanManageEvents() bool {
	return o.VerificationStatus == StatusApproved
}
