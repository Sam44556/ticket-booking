package pos

import "errors"

var (
	ErrStaffNotFound      = errors.New("POS staff not found")
	ErrUserNotFound       = errors.New("user not found")
	ErrOrganizerNotFound  = errors.New("organizer not found")
	ErrUnauthorized       = errors.New("you are not authorized")
	ErrInvalidStaffRole   = errors.New("invalid staff role")
	ErrInvalidStaffInput  = errors.New("invalid staff input")
	ErrEmailAlreadyExists = errors.New("a user with this email already exists")
	ErrStaffAlreadyExists = errors.New("user is already assigned to this organizer")
	ErrCannotRemoveSelf   = errors.New("you cannot remove yourself")
	ErrCashSaleFailed     = errors.New("cash sale failed")
	ErrInvalidSale        = errors.New("invalid cash sale")
)
