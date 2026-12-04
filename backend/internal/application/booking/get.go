package booking

import (
	"context"
	"errors"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

type GetUseCase struct {
	bookings bookingdomain.Repository
}

func NewGetUseCase(
	bookings bookingdomain.Repository,
) *GetUseCase {
	return &GetUseCase{
		bookings: bookings,
	}
}

func (uc *GetUseCase) Execute(
	ctx context.Context,
	userID string,
	bookingID string,
) (*bookingdomain.Booking, error) {

	// 1. Find the booking.
	existing, err := uc.bookings.GetByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, bookingdomain.ErrBookingNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}

	// 2. Check that this booking belongs to the logged-in customer.
	if existing.CustomerUserID != userID {
		return nil, ErrUnauthorized
	}

	return existing, nil
}
