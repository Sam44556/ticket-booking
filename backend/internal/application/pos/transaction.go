package pos

import (
	"context"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type CashSaleItem struct {
	TicketTypeID string
	Quantity     int
}

type CashSaleCommand struct {
	EventID       string
	OrganizerID   string
	SoldByUserID  string

	BuyerName     string
	BuyerEmail    string
	BuyerPhone    string
	PaymentMethod string

	Items []CashSaleItem

	CashReference string
	Now           time.Time
}

type IssuedTicket struct {
	ID         string
	TicketCode string
	QRCode     string
	TicketName string
}

type CashSaleResult struct {
	Booking       *bookingdomain.Booking
	Payment       *paymentdomain.Payment
	Tickets       []string
	IssuedTickets []IssuedTicket
}

type POSTransaction interface {
	CompleteCashSale(
		ctx context.Context,
		command CashSaleCommand,
	) (*CashSaleResult, error)
}
