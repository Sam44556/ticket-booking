package booking

import (
	"database/sql"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

type bookingRow struct {
	ID               string
	BookingReference string
	EventID          string
	CustomerUserID   sql.NullString
	BuyerName        string
	BuyerEmail       sql.NullString
	BuyerPhone       sql.NullString
	SalesChannel     string
	SoldByUserID     sql.NullString
	TotalAmount      int64
	Currency         string
	Status           string
	IdempotencyKey   sql.NullString
	ExpiresAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type bookingItemRow struct {
	ID           string
	BookingID    string
	EventID      string
	TicketTypeID string
	Quantity     int
	UnitPrice    int64
	Subtotal     int64
}

func (r *bookingRow) toDomain() *bookingdomain.Booking {
	return &bookingdomain.Booking{
		ID:               r.ID,
		BookingReference: r.BookingReference,
		EventID:          r.EventID,
		CustomerUserID:   r.CustomerUserID.String,
		BuyerName:        r.BuyerName,
		BuyerEmail:       r.BuyerEmail.String,
		BuyerPhone:       r.BuyerPhone.String,
		SalesChannel:     bookingdomain.SalesChannel(r.SalesChannel),
		SoldByUserID:     r.SoldByUserID.String,
		TotalAmount:      r.TotalAmount,
		Status:           bookingdomain.Status(r.Status),
		IdempotencyKey:   r.IdempotencyKey.String,
		ExpiresAt:        r.ExpiresAt,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}

func (r *bookingItemRow) toDomain() bookingdomain.BookingItem {
	return bookingdomain.BookingItem{
		ID:           r.ID,
		BookingID:    r.BookingID,
		EventID:      r.EventID,
		TicketTypeID: r.TicketTypeID,
		Quantity:     r.Quantity,
		UnitPrice:    r.UnitPrice,
		Subtotal:     r.Subtotal,
	}
}
