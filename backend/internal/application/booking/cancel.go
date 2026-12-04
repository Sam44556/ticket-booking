package booking

import (
	"context"
	"errors"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

type CancelUseCase struct {
	bookings bookingdomain.Repository
	tx       BookingTransaction
}

func NewCancelUseCase(
	bookings bookingdomain.Repository,
	tx BookingTransaction,
) *CancelUseCase {
	return &CancelUseCase{
		bookings: bookings,
		tx:       tx,
	}
}

func (uc *CancelUseCase) Execute(
	ctx context.Context,
	userID string,
	bookingID string,
) error {

	// 1. Find the booking.
	existing, err := uc.bookings.GetByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, bookingdomain.ErrBookingNotFound) {
			return ErrBookingNotFound
		}
		return err
	}

	// 2. Check that the booking belongs to this customer.
	if existing.CustomerUserID != userID {
		return ErrUnauthorized
	}

	// 3. Change the booking status to cancelled.
	if err := existing.Cancel(); err != nil {
		return err
	}

	// 4. Update timestamp.
	existing.UpdatedAt = time.Now()

	// 5. Save the cancellation and release inventory atomically.
	return uc.tx.CancelAndReleaseInventory(ctx, existing)
}
