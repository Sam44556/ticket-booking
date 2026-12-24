package booking

import (
	"context"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type handlerBookingRepo struct{}

func newHandlerBookingRepo() *handlerBookingRepo { return &handlerBookingRepo{} }

func (handlerBookingRepo) Create(context.Context, *bookingdomain.Booking) error { return nil }
func (handlerBookingRepo) GetByID(context.Context, string) (*bookingdomain.Booking, error) {
	return nil, bookingdomain.ErrBookingNotFound
}
func (handlerBookingRepo) GetByReference(context.Context, string) (*bookingdomain.Booking, error) {
	return nil, bookingdomain.ErrBookingNotFound
}
func (handlerBookingRepo) GetByUserID(context.Context, string) ([]*bookingdomain.Booking, error) {
	return nil, nil
}
func (handlerBookingRepo) GetByIdempotencyKey(context.Context, string) (*bookingdomain.Booking, error) {
	return nil, bookingdomain.ErrBookingNotFound
}
func (handlerBookingRepo) Update(context.Context, *bookingdomain.Booking) error { return nil }

type handlerEventRepo struct {
	byID map[string]*eventdomain.Event
}

func (f *handlerEventRepo) Create(context.Context, *eventdomain.Event) error { return nil }
func (f *handlerEventRepo) GetByID(_ context.Context, id string) (*eventdomain.Event, error) {
	e, ok := f.byID[id]
	if !ok {
		return nil, eventdomain.ErrEventNotFound
	}
	return e, nil
}
func (f *handlerEventRepo) GetByOrganizerID(context.Context, string) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *handlerEventRepo) GetPublished(context.Context) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *handlerEventRepo) GetPublishedByID(ctx context.Context, id string) (*eventdomain.Event, error) {
	return f.GetByID(ctx, id)
}
func (f *handlerEventRepo) Update(context.Context, *eventdomain.Event) error { return nil }
func (f *handlerEventRepo) Delete(context.Context, string) error             { return nil }

type handlerTicketRepo struct {
	byID map[string]*ticketdomain.TicketType
}

func (f *handlerTicketRepo) Create(context.Context, *ticketdomain.TicketType) error { return nil }
func (f *handlerTicketRepo) GetByID(_ context.Context, id string) (*ticketdomain.TicketType, error) {
	tt, ok := f.byID[id]
	if !ok {
		return nil, ticketdomain.ErrTicketTypeNotFound
	}
	return tt, nil
}
func (f *handlerTicketRepo) GetByEventID(context.Context, string) ([]*ticketdomain.TicketType, error) {
	return nil, nil
}
func (f *handlerTicketRepo) Update(context.Context, *ticketdomain.TicketType) error { return nil }
func (f *handlerTicketRepo) Delete(context.Context, string) error                   { return nil }

type handlerBookingTx struct{}

func (handlerBookingTx) CreateWithInventoryReservation(context.Context, *bookingdomain.Booking) error {
	return nil
}
func (handlerBookingTx) CancelAndReleaseInventory(context.Context, *bookingdomain.Booking) error {
	return nil
}
func (handlerBookingTx) ExpireAndReleaseInventory(context.Context, *bookingdomain.Booking) error {
	return nil
}
