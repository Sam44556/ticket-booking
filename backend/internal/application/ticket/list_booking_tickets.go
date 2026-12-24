package ticket

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrBookingTicketsNotFound = errors.New("booking tickets not found")

type IssuedTicket struct {
	ID            string
	BookingID     string
	BookingItemID string
	EventID       string
	TicketTypeID  string
	QRCode        string
	Status        string
	IssuedAt      time.Time
}

type IssuedTicketReader interface {
	GetIssuedByBookingID(ctx context.Context, bookingID, userID string) ([]IssuedTicket, error)
}

type ListBookingTicketsUseCase struct {
	tickets IssuedTicketReader
}

func NewListBookingTicketsUseCase(tickets IssuedTicketReader) *ListBookingTicketsUseCase {
	return &ListBookingTicketsUseCase{tickets: tickets}
}

func (uc *ListBookingTicketsUseCase) Execute(
	ctx context.Context,
	bookingID string,
	userID string,
) ([]IssuedTicket, error) {
	if strings.TrimSpace(bookingID) == "" || strings.TrimSpace(userID) == "" {
		return nil, ErrBookingTicketsNotFound
	}
	return uc.tickets.GetIssuedByBookingID(ctx, bookingID, userID)
}
