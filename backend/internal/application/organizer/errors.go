package organizer

import "errors"

var (
	ErrOrganizerAlreadyExists = errors.New("user already has an organizer account")
	ErrOrganizerNotFound      = errors.New("organizer not found")
	ErrUserNotFound           = errors.New("user not found")
	ErrUnauthorized           = errors.New("you are not authorized to perform this action")
	ErrInvalidInput           = errors.New("invalid organizer input")
)
