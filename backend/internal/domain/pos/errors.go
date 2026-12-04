package pos

import "errors"

var (
	ErrOrganizerIDRequired     = errors.New("organizer ID is required")
	ErrUserIDRequired          = errors.New("user ID is required")
	ErrAssignedByRequired      = errors.New("assigned by user ID is required")
	ErrInvalidStaffRole        = errors.New("invalid staff role")
	ErrStaffNotFound           = errors.New("staff member not found")
	ErrStaffAlreadyExists      = errors.New("staff member already assigned to this organizer")
	ErrUnauthorizedStaffAction = errors.New("staff member is not authorized to perform this action")
)
