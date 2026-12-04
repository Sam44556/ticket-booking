package booking

import (
	"context"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

// BookingTransaction defines operations that must happen atomically
// within a database transaction to ensure data consistency.
type BookingTransaction interface {
	// CreateWithInventoryReservation creates the booking and its items,
	// and reserves ticket inventory atomically.
	// All operations must succeed together or all must roll back.
	CreateWithInventoryReservation(
		ctx context.Context,
		newBooking *bookingdomain.Booking,
	) error

	// CancelAndReleaseInventory cancels a pending booking and releases
	// its reserved ticket quantities atomically.
	// The booking update and inventory release must happen together.
	CancelAndReleaseInventory(
		ctx context.Context,
		existing *bookingdomain.Booking,
	) error

	// ExpireAndReleaseInventory expires a pending booking and releases
	// its reserved ticket quantities atomically.
	// The booking update and inventory release must happen together.
	ExpireAndReleaseInventory(
		ctx context.Context,
		existing *bookingdomain.Booking,
	) error
}
