package event

import "errors"

var (
	ErrOrganizerNotFound          = errors.New("organizer not found")
	ErrEventNotFound              = errors.New("event not found")
	ErrUnauthorized               = errors.New("you are not authorized to manage this event")
	ErrOrganizerNotApproved       = errors.New("organizer is not approved")
	ErrInvalidInput               = errors.New("invalid event information")
	ErrCannotDeletePublishedEvent = errors.New("only draft events can be deleted")
)
