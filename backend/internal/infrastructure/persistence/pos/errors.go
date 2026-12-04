package pos

import "errors"

var (
	ErrStaffNotFound      = errors.New("POS staff not found")
	ErrStaffAlreadyExists = errors.New("POS staff already assigned")
)
