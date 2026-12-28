package booking

import (
	"context"
	"errors"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
	"github.com/google/uuid"
)

const bookingExpirationMinutes = 15

type CreateItemInput struct {
	TicketTypeID string
	Quantity     int
}

type CreateInput struct {
	CustomerUserID string
	EventID        string
	BuyerName      string
	BuyerEmail     string
	BuyerPhone     string
	IdempotencyKey string
	Items          []CreateItemInput
}

type CreateUseCase struct {
	bookings bookingdomain.Repository
	events   eventdomain.Repository
	tickets  ticketdomain.Repository
	tx       BookingTransaction
}

func NewCreateUseCase(
	bookings bookingdomain.Repository,
	events eventdomain.Repository,
	tickets ticketdomain.Repository,
	tx BookingTransaction,
) *CreateUseCase {
	return &CreateUseCase{
		bookings: bookings,
		events:   events,
		tickets:  tickets,
		tx:       tx,
	}
}

func (uc *CreateUseCase) Execute(
	ctx context.Context,
	input CreateInput,
) (*bookingdomain.Booking, error) {

	// 1. An idempotency key prevents duplicate booking requests.
	if input.IdempotencyKey == "" {
		return nil, ErrIdempotencyKeyRequired
	}

	// 2. Check whether this request was already processed.
	existingBooking, err := uc.bookings.GetByIdempotencyKey(
		ctx,
		input.IdempotencyKey,
	)

	if err == nil && existingBooking != nil {
		return existingBooking, nil
	}

	if err != nil && !errors.Is(err, bookingdomain.ErrBookingNotFound) {
		return nil, err
	}

	// 3. Check the event.
	event, err := uc.events.GetByID(ctx, input.EventID)
	if err != nil {
		if errors.Is(err, eventdomain.ErrEventNotFound) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}

	now := time.Now()

	// 4. Event must be published to sell tickets.
	if !event.CanSellTickets() {
		return nil, ErrEventNotAvailable
	}

	// 5. Check that the customer selected at least one ticket.
	if len(input.Items) == 0 {
		return nil, ErrInvalidInput
	}

	newBooking := &bookingdomain.Booking{
		ID:               uuid.New().String(),
		BookingReference: generateBookingReference(),
		EventID:          input.EventID,
		CustomerUserID:   input.CustomerUserID,
		BuyerName:        input.BuyerName,
		BuyerEmail:       input.BuyerEmail,
		BuyerPhone:       input.BuyerPhone,
		SalesChannel:     bookingdomain.ChannelOnline,
		Status:           bookingdomain.StatusPending,
		IdempotencyKey:   input.IdempotencyKey,
		ExpiresAt:        timePtr(now.Add(bookingExpirationMinutes * time.Minute)),
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	var totalAmount int64

	// 6. Check every selected ticket type and calculate the price.
	for _, item := range input.Items {

		if item.Quantity <= 0 {
			return nil, ErrInvalidInput
		}

		ticketType, err := uc.tickets.GetByID(ctx, item.TicketTypeID)
		if err != nil {
			if errors.Is(err, ticketdomain.ErrTicketTypeNotFound) {
				return nil, ErrTicketTypeNotFound
			}
			return nil, err
		}

		// 7. Ticket type must belong to this event.
		if ticketType.EventID != input.EventID {
			return nil, ErrInvalidInput
		}

		// 8. Ticket type must be active and available for sale.
		if err := ticketType.CanSell(item.Quantity, now); err != nil {
			if errors.Is(err, ticketdomain.ErrInsufficientInventory) {
				return nil, ErrInsufficientTickets
			}
			return nil, errors.Join(ErrTicketNotAvailable, err)
		}

		// 9. Check the requested quantity (early check, final check in transaction).
		if item.Quantity > ticketType.AvailableQuantity() {
			return nil, ErrInsufficientTickets
		}

		subtotal := ticketType.Price * int64(item.Quantity)

		newItem := bookingdomain.BookingItem{
			ID:           uuid.New().String(),
			BookingID:    newBooking.ID,
			EventID:      input.EventID,
			TicketTypeID: ticketType.ID,
			Quantity:     item.Quantity,
			UnitPrice:    ticketType.Price,
			Subtotal:     subtotal,
		}

		if err := newItem.Validate(); err != nil {
			return nil, errors.Join(ErrInvalidInput, err)
		}

		newBooking.Items = append(newBooking.Items, newItem)
		totalAmount += subtotal
	}

	// 10. Set the calculated total amount.
	newBooking.TotalAmount = totalAmount

	// 11. Validate the complete booking.
	if err := newBooking.Validate(); err != nil {
		return nil, errors.Join(ErrInvalidInput, err)
	}

	// 12. Save booking and reserve inventory in one DB transaction.
	if err := uc.tx.CreateWithInventoryReservation(ctx, newBooking); err != nil {

		// A concurrent request may have used the same idempotency key.
		// Check whether that request already created the booking.
		existingBooking, lookupErr := uc.bookings.GetByIdempotencyKey(
			ctx,
			input.IdempotencyKey,
		)

		if lookupErr == nil && existingBooking != nil {
			return existingBooking, nil
		}

		if errors.Is(err, ticketdomain.ErrInsufficientInventory) {
			return nil, ErrInsufficientTickets
		}

		return nil, err
	}

	return newBooking, nil
}

func timePtr(value time.Time) *time.Time {
	return &value
}

func generateBookingReference() string {
	// Generate a short reference code
	// Format: BK-XXXXXX (6 uppercase alphanumeric characters)
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // No O/0, I/1 confusion
	const length = 6
	
	id := uuid.New().String()
	ref := "BK-"
	
	// Use UUID bytes to generate deterministic reference
	for i := 0; i < length; i++ {
		ref += string(charset[id[i]%byte(len(charset))])
	}
	
	return ref
}
