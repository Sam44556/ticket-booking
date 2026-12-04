package ticket

import (
	"database/sql"
	"time"

	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type ticketTypeRow struct {
	ID               string
	EventID          string
	Name             string
	Type             string
	Description      sql.NullString
	Price            int64
	QuantityTotal    int
	QuantitySold     int
	QuantityReserved int
	MaxPerOrder      int
	SalesStartsAt    *time.Time
	SalesEndsAt      *time.Time
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (r *ticketTypeRow) toDomain() *ticketdomain.TicketType {
	return &ticketdomain.TicketType{
		ID:               r.ID,
		EventID:          r.EventID,
		Name:             r.Name,
		Type:             ticketdomain.Type(r.Type),
		Description:      r.Description.String,
		Price:            r.Price,
		QuantityTotal:    r.QuantityTotal,
		QuantitySold:     r.QuantitySold,
		QuantityReserved: r.QuantityReserved,
		MaxPerOrder:      r.MaxPerOrder,
		SalesStartsAt:    r.SalesStartsAt,
		SalesEndsAt:      r.SalesEndsAt,
		IsActive:         r.IsActive,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}
