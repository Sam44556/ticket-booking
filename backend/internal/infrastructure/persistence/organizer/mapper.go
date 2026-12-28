package organizer

import (
	"database/sql"
	"time"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
)

type organizerRow struct {
	ID                   string
	UserID               string
	OrganizationName     string
	ContactEmail         sql.NullString
	ContactPhone         sql.NullString
	Description          sql.NullString
	Address              sql.NullString
	VerificationDocument sql.NullString
	VerificationStatus   string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (r *organizerRow) toDomain() *organizerdomain.Organizer {
	return &organizerdomain.Organizer{
		ID:                   r.ID,
		UserID:               r.UserID,
		OrganizationName:     r.OrganizationName,
		ContactEmail:         r.ContactEmail.String,
		ContactPhone:         r.ContactPhone.String,
		Description:          r.Description.String,
		Address:              r.Address.String,
		VerificationDocument: r.VerificationDocument.String,
		VerificationStatus:   organizerdomain.VerificationStatus(r.VerificationStatus),
		CreatedAt:            r.CreatedAt,
		UpdatedAt:            r.UpdatedAt,
	}
}
