package user

import "errors"

var (
	ErrInvalidFullName     = errors.New("full name is required")
	ErrInvalidEmail        = errors.New("email is required")
	ErrInvalidPasswordHash = errors.New("password hash is required")
	ErrInvalidRole         = errors.New("invalid user role")
	ErrUserNotFound        = errors.New("user not found")
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrUserInactive        = errors.New("user account is inactive")
)
