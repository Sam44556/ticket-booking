package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

func publishedEvent() *eventdomain.Event {
	return &eventdomain.Event{
		ID:          "event-1",
		OrganizerID: "org-1",
		Title:       "Live Night",
		Category:    eventdomain.CategoryConcert,
		VenueName:   "Hall",
		StartsAt:    time.Now().Add(24 * time.Hour),
		EndsAt:      time.Now().Add(26 * time.Hour),
		Status:      eventdomain.StatusPublished,
	}
}

func sellableTicket() *ticketdomain.TicketType {
	return &ticketdomain.TicketType{
		ID:            "tt-1",
		EventID:       "event-1",
		Name:          "Regular",
		Type:          ticketdomain.TypeRegular,
		Price:         1500,
		QuantityTotal: 10,
		MaxPerOrder:   4,
		IsActive:      true,
	}
}

func validCreateInput() CreateInput {
	return CreateInput{
		CustomerUserID: "user-1",
		EventID:        "event-1",
		BuyerName:      "Ada Lovelace",
		BuyerEmail:     "ada@example.com",
		BuyerPhone:     "0911000000",
		IdempotencyKey: "idem-12345678",
		Items: []CreateItemInput{{
			TicketTypeID: "tt-1",
			Quantity:     2,
		}},
	}
}

func TestCreateBookingUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("creates a pending booking and reserves inventory", func(t *testing.T) {
		bookings := newFakeBookingRepo()
		events := &fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": publishedEvent()}}
		tickets := &fakeTicketRepo{byID: map[string]*ticketdomain.TicketType{"tt-1": sellableTicket()}}
		tx := &fakeBookingTx{}
		uc := NewCreateUseCase(bookings, events, tickets, tx)

		created, err := uc.Execute(ctx, validCreateInput())
		if err != nil {
			t.Fatal(err)
		}
		if created.Status != bookingdomain.StatusPending {
			t.Fatalf("status = %s", created.Status)
		}
		if created.TotalAmount != 3000 {
			t.Fatalf("total = %d, want 3000", created.TotalAmount)
		}
		if created.SalesChannel != bookingdomain.ChannelOnline {
			t.Fatalf("channel = %s", created.SalesChannel)
		}
		if len(tx.created) != 1 {
			t.Fatalf("expected one reservation, got %d", len(tx.created))
		}
		if tx.created[0].Items[0].Quantity != 2 || tx.created[0].Items[0].UnitPrice != 1500 {
			t.Fatalf("item not stored from ticket price: %+v", tx.created[0].Items[0])
		}
	})

	t.Run("returns the existing booking for a repeated idempotency key", func(t *testing.T) {
		existing := &bookingdomain.Booking{ID: "existing", IdempotencyKey: "idem-12345678", Status: bookingdomain.StatusPending}
		bookings := newFakeBookingRepo()
		bookings.byKey[existing.IdempotencyKey] = existing
		tx := &fakeBookingTx{}
		uc := NewCreateUseCase(bookings, &fakeEventRepo{}, &fakeTicketRepo{}, tx)

		got, err := uc.Execute(ctx, validCreateInput())
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != "existing" {
			t.Fatalf("got %s", got.ID)
		}
		if len(tx.created) != 0 {
			t.Fatal("duplicate request must not reserve inventory again")
		}
	})

	t.Run("rejects a missing idempotency key", func(t *testing.T) {
		uc := NewCreateUseCase(newFakeBookingRepo(), &fakeEventRepo{}, &fakeTicketRepo{}, &fakeBookingTx{})
		input := validCreateInput()
		input.IdempotencyKey = ""
		_, err := uc.Execute(ctx, input)
		if !errors.Is(err, ErrIdempotencyKeyRequired) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects a missing event", func(t *testing.T) {
		uc := NewCreateUseCase(newFakeBookingRepo(), &fakeEventRepo{byID: map[string]*eventdomain.Event{}}, &fakeTicketRepo{}, &fakeBookingTx{})
		_, err := uc.Execute(ctx, validCreateInput())
		if !errors.Is(err, ErrEventNotFound) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects a cancelled event", func(t *testing.T) {
		event := publishedEvent()
		event.Status = eventdomain.StatusCancelled
		tx := &fakeBookingTx{}
		uc := NewCreateUseCase(
			newFakeBookingRepo(),
			&fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": event}},
			&fakeTicketRepo{byID: map[string]*ticketdomain.TicketType{"tt-1": sellableTicket()}},
			tx,
		)
		_, err := uc.Execute(ctx, validCreateInput())
		if !errors.Is(err, ErrEventNotAvailable) {
			t.Fatalf("got %v", err)
		}
		if len(tx.created) != 0 {
			t.Fatal("cancelled event must not create a booking")
		}
	})

	t.Run("rejects zero quantity", func(t *testing.T) {
		tx := &fakeBookingTx{}
		uc := NewCreateUseCase(
			newFakeBookingRepo(),
			&fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": publishedEvent()}},
			&fakeTicketRepo{},
			tx,
		)
		input := validCreateInput()
		input.Items[0].Quantity = 0
		_, err := uc.Execute(ctx, input)
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v", err)
		}
		if len(tx.created) != 0 {
			t.Fatal("invalid quantity must not create a booking")
		}
	})

	t.Run("rejects a missing ticket type", func(t *testing.T) {
		uc := NewCreateUseCase(
			newFakeBookingRepo(),
			&fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": publishedEvent()}},
			&fakeTicketRepo{byID: map[string]*ticketdomain.TicketType{}},
			&fakeBookingTx{},
		)
		_, err := uc.Execute(ctx, validCreateInput())
		if !errors.Is(err, ErrTicketTypeNotFound) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects a ticket type from another event", func(t *testing.T) {
		ticket := sellableTicket()
		ticket.EventID = "other-event"
		uc := NewCreateUseCase(
			newFakeBookingRepo(),
			&fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": publishedEvent()}},
			&fakeTicketRepo{byID: map[string]*ticketdomain.TicketType{"tt-1": ticket}},
			&fakeBookingTx{},
		)
		_, err := uc.Execute(ctx, validCreateInput())
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects insufficient inventory", func(t *testing.T) {
		ticket := sellableTicket()
		ticket.QuantityTotal = 1
		tx := &fakeBookingTx{}
		uc := NewCreateUseCase(
			newFakeBookingRepo(),
			&fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": publishedEvent()}},
			&fakeTicketRepo{byID: map[string]*ticketdomain.TicketType{"tt-1": ticket}},
			tx,
		)
		_, err := uc.Execute(ctx, validCreateInput())
		if !errors.Is(err, ErrInsufficientTickets) {
			t.Fatalf("got %v", err)
		}
		if len(tx.created) != 0 {
			t.Fatal("insufficient inventory must not reserve tickets")
		}
	})

	t.Run("returns a repository error without hiding it", func(t *testing.T) {
		tx := &fakeBookingTx{err: errors.New("db down")}
		uc := NewCreateUseCase(
			newFakeBookingRepo(),
			&fakeEventRepo{byID: map[string]*eventdomain.Event{"event-1": publishedEvent()}},
			&fakeTicketRepo{byID: map[string]*ticketdomain.TicketType{"tt-1": sellableTicket()}},
			tx,
		)
		_, err := uc.Execute(ctx, validCreateInput())
		if err == nil || err.Error() != "db down" {
			t.Fatalf("got %v", err)
		}
	})
}
