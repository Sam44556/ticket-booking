package booking

import (
	"context"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type fakeBookingRepo struct {
	byID         map[string]*bookingdomain.Booking
	byKey        map[string]*bookingdomain.Booking
	lookupErr    error
	getByIDErr   error
}

func newFakeBookingRepo() *fakeBookingRepo {
	return &fakeBookingRepo{
		byID:  map[string]*bookingdomain.Booking{},
		byKey: map[string]*bookingdomain.Booking{},
	}
}

func (f *fakeBookingRepo) Create(context.Context, *bookingdomain.Booking) error { return nil }

func (f *fakeBookingRepo) GetByID(_ context.Context, id string) (*bookingdomain.Booking, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	b, ok := f.byID[id]
	if !ok {
		return nil, bookingdomain.ErrBookingNotFound
	}
	return b, nil
}

func (f *fakeBookingRepo) GetByReference(context.Context, string) (*bookingdomain.Booking, error) {
	return nil, bookingdomain.ErrBookingNotFound
}

func (f *fakeBookingRepo) GetByUserID(_ context.Context, userID string) ([]*bookingdomain.Booking, error) {
	var found []*bookingdomain.Booking
	for _, b := range f.byID {
		if b.CustomerUserID == userID {
			found = append(found, b)
		}
	}
	return found, nil
}

func (f *fakeBookingRepo) GetByIdempotencyKey(_ context.Context, key string) (*bookingdomain.Booking, error) {
	if f.lookupErr != nil {
		return nil, f.lookupErr
	}
	b, ok := f.byKey[key]
	if !ok {
		return nil, bookingdomain.ErrBookingNotFound
	}
	return b, nil
}

func (f *fakeBookingRepo) Update(context.Context, *bookingdomain.Booking) error { return nil }

type fakeEventRepo struct {
	byID map[string]*eventdomain.Event
	err  error
}

func (f *fakeEventRepo) Create(context.Context, *eventdomain.Event) error { return nil }
func (f *fakeEventRepo) GetByID(_ context.Context, id string) (*eventdomain.Event, error) {
	if f.err != nil {
		return nil, f.err
	}
	ev, ok := f.byID[id]
	if !ok {
		return nil, eventdomain.ErrEventNotFound
	}
	return ev, nil
}
func (f *fakeEventRepo) GetByOrganizerID(context.Context, string) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *fakeEventRepo) GetPublished(context.Context) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *fakeEventRepo) GetPublishedByID(ctx context.Context, id string) (*eventdomain.Event, error) {
	return f.GetByID(ctx, id)
}
func (f *fakeEventRepo) Update(context.Context, *eventdomain.Event) error { return nil }
func (f *fakeEventRepo) Delete(context.Context, string) error             { return nil }

type fakeTicketRepo struct {
	byID map[string]*ticketdomain.TicketType
}

func (f *fakeTicketRepo) Create(context.Context, *ticketdomain.TicketType) error { return nil }
func (f *fakeTicketRepo) GetByID(_ context.Context, id string) (*ticketdomain.TicketType, error) {
	tt, ok := f.byID[id]
	if !ok {
		return nil, ticketdomain.ErrTicketTypeNotFound
	}
	return tt, nil
}
func (f *fakeTicketRepo) GetByEventID(context.Context, string) ([]*ticketdomain.TicketType, error) {
	return nil, nil
}
func (f *fakeTicketRepo) Update(context.Context, *ticketdomain.TicketType) error { return nil }
func (f *fakeTicketRepo) Delete(context.Context, string) error                   { return nil }

type fakeBookingTx struct {
	created  []*bookingdomain.Booking
	canceled []*bookingdomain.Booking
	expired  []*bookingdomain.Booking
	err      error
}

func (f *fakeBookingTx) CreateWithInventoryReservation(_ context.Context, b *bookingdomain.Booking) error {
	if f.err != nil {
		return f.err
	}
	f.created = append(f.created, b)
	return nil
}

func (f *fakeBookingTx) CancelAndReleaseInventory(_ context.Context, b *bookingdomain.Booking) error {
	if f.err != nil {
		return f.err
	}
	f.canceled = append(f.canceled, b)
	return nil
}

func (f *fakeBookingTx) ExpireAndReleaseInventory(_ context.Context, b *bookingdomain.Booking) error {
	if f.err != nil {
		return f.err
	}
	f.expired = append(f.expired, b)
	return nil
}
