package booking

import (
	"context"
	"errors"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

type GetByReferenceUseCase struct {
	bookings bookingdomain.Repository
}

func NewGetByReferenceUseCase(
	bookings bookingdomain.Repository,
) *GetByReferenceUseCase {
	return &GetByReferenceUseCase{
		bookings: bookings,
	}
}

func (uc *GetByReferenceUseCase) Execute(
	ctx context.Context,
	userID string,
	reference string,
) (*bookingdomain.Booking, error) {

	// 1. Find the booking using its reference.
	existing, err := uc.bookings.GetByReference(ctx, reference)
	if err != nil {
		if errors.Is(err, bookingdomain.ErrBookingNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}

	// 2. Check ownership.
	if existing.CustomerUserID != userID {
		return nil, ErrUnauthorized
	}

	return existing, nil
}
