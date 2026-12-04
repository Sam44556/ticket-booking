package user

import (
	"time"

	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type userRow struct {
	ID           string
	FullName     string
	Email        string
	Phone        string
	PasswordHash string
	Role         string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (r *userRow) toDomain() *userdomain.User {
	return &userdomain.User{
		ID:           r.ID,
		FullName:     r.FullName,
		Email:        r.Email,
		Phone:        r.Phone,
		PasswordHash: r.PasswordHash,
		Role:         userdomain.Role(r.Role),
		IsActive:     r.IsActive,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}
