package booking

import (
	"context"
	"errors"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

type ExpireUseCase struct {
	bookings bookingdomain.Repository
	tx       BookingTransaction
}

func NewExpireUseCase(
	bookings bookingdomain.Repository,
	tx BookingTransaction,
) *ExpireUseCase {
	return &ExpireUseCase{
		bookings: bookings,
		tx:       tx,
	}
}

func (uc *ExpireUseCase) Execute(
	ctx context.Context,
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

	// 2. Check whether the booking has already expired.
	now := time.Now()

	if !existing.IsExpired(now) {
		return nil
	}

	// 3. Change the status to expired.
	if err := existing.Expire(now); err != nil {
		return err
	}

	// 4. Update timestamp.
	existing.UpdatedAt = now

	// 5. Save expiration and release inventory atomically.
	return uc.tx.ExpireAndReleaseInventory(ctx, existing)
}
