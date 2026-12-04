package booking

import (
	"context"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

type ListUseCase struct {
	bookings bookingdomain.Repository
}

func NewListUseCase(
	bookings bookingdomain.Repository,
) *ListUseCase {
	return &ListUseCase{
		bookings: bookings,
	}
}

func (uc *ListUseCase) Execute(
	ctx context.Context,
	userID string,
) ([]*bookingdomain.Booking, error) {

	// Get all bookings belonging to this customer.
	return uc.bookings.GetByUserID(ctx, userID)
}
