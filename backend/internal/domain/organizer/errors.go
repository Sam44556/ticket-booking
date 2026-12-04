package organizer

import "errors"

var (
	ErrUserIDRequired            = errors.New("user ID is required")
	ErrOrganizationNameRequired  = errors.New("organization name is required")
	ErrContactEmailRequired      = errors.New("contact email is required")
	ErrInvalidVerificationStatus = errors.New("invalid verification status")
	ErrOrganizerNotFound         = errors.New("organizer not found")
	ErrOrganizerAlreadyExists    = errors.New("organizer profile already exists for this user")
	ErrOrganizerAlreadyReviewed  = errors.New("organizer application has already been reviewed")
	ErrOrganizerNotApproved      = errors.New("organizer is not approved")
)
