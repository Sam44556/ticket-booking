package user

import (
	"strings"
	"time"
)

type Role string

const (
	RoleCustomer    Role = "customer"
	RoleOrganizer   Role = "organizer"
	RolePOSOperator Role = "pos_operator"
	RoleScanner     Role = "scanner"
	RoleAdmin       Role = "admin"
)

type User struct {
	ID           string
	FullName     string
	Email        string
	Phone        string
	PasswordHash string
	Role         Role
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) Validate() error {
	if strings.TrimSpace(u.FullName) == "" {
		return ErrInvalidFullName
	}

	if strings.TrimSpace(u.Email) == "" {
		return ErrInvalidEmail
	}

	if strings.TrimSpace(u.PasswordHash) == "" {
		return ErrInvalidPasswordHash
	}

	if u.Role != RoleCustomer && 
	   u.Role != RoleOrganizer && 
	   u.Role != RolePOSOperator && 
	   u.Role != RoleScanner && 
	   u.Role != RoleAdmin {
		return ErrInvalidRole
	}

	return nil
}

func (u *User) Activate() {
	u.IsActive = true
}

func (u *User) Deactivate() {
	u.IsActive = false
}
