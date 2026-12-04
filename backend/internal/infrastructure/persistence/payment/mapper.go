package payment

import (
	"database/sql"
	"time"

	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type paymentRow struct {
	ID                string
	BookingID         string
	Method            string
	Status            string
	Amount            int64
	ProviderReference sql.NullString
	IdempotencyKey    string
	ProcessedByUserID sql.NullString
	ProcessedAt       *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (r *paymentRow) toDomain() *paymentdomain.Payment {
	return &paymentdomain.Payment{
		ID:                r.ID,
		BookingID:         r.BookingID,
		Method:            paymentdomain.Method(r.Method),
		Status:            paymentdomain.Status(r.Status),
		Amount:            r.Amount,
		ProviderReference: r.ProviderReference.String,
		IdempotencyKey:    r.IdempotencyKey,
		ProcessedByUserID: r.ProcessedByUserID.String,
		ProcessedAt:       r.ProcessedAt,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}
