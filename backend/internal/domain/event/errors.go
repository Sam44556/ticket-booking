package event

import "errors"

var (
	ErrOrganizerIDRequired      = errors.New("organizer ID is required")
	ErrTitleRequired            = errors.New("event title is required")
	ErrVenueRequired            = errors.New("event venue is required")
	ErrInvalidEventDate         = errors.New("invalid event dates")
	ErrInvalidCategory          = errors.New("invalid event category")
	ErrInvalidStatus            = errors.New("invalid event status")
	ErrEventNotFound            = errors.New("event not found")
	ErrEventCannotBePublished   = errors.New("event cannot be published")
	ErrEventCannotBeCancelled   = errors.New("event cannot be cancelled")
	ErrEventNotAvailableForSale = errors.New("event is not available for ticket sales")
)
