package booking

import (
	"errors"
	"testing"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

func TestPersistenceErrorsAliasDomainErrors(t *testing.T) {
	if !errors.Is(ErrBookingNotFound, bookingdomain.ErrBookingNotFound) {
		t.Fatal("ErrBookingNotFound must match bookingdomain.ErrBookingNotFound")
	}
	if !errors.Is(ErrBookingAlreadyExists, bookingdomain.ErrBookingAlreadyExists) {
		t.Fatal("ErrBookingAlreadyExists must match bookingdomain.ErrBookingAlreadyExists")
	}
	if !errors.Is(ErrInventoryUnavailable, ticketdomain.ErrInsufficientInventory) {
		t.Fatal("ErrInventoryUnavailable must match ticketdomain.ErrInsufficientInventory")
	}
}
