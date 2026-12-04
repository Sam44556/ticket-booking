package pos

import (
	"time"

	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

type staffRow struct {
	ID          string
	OrganizerID string
	UserID      string
	AssignedBy  string
	Role        string
	CreatedAt   time.Time
}

func (r *staffRow) toDomain() *posdomain.Staff {
	return &posdomain.Staff{
		ID:          r.ID,
		OrganizerID: r.OrganizerID,
		UserID:      r.UserID,
		AssignedBy:  r.AssignedBy,
		StaffRole:   posdomain.StaffRole(r.Role),
		CreatedAt:   r.CreatedAt,
	}
}
