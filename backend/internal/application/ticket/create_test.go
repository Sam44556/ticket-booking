package ticket

import (
	"context"
	"errors"
	"testing"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
)

type fakeOrganizers struct {
	byUser map[string]*organizerdomain.Organizer
}

func (f *fakeOrganizers) Create(context.Context, *organizerdomain.Organizer) error { return nil }
func (f *fakeOrganizers) GetByID(context.Context, string) (*organizerdomain.Organizer, error) {
	return nil, organizerdomain.ErrOrganizerNotFound
}
func (f *fakeOrganizers) GetByUserID(_ context.Context, userID string) (*organizerdomain.Organizer, error) {
	o, ok := f.byUser[userID]
	if !ok {
		return nil, organizerdomain.ErrOrganizerNotFound
	}
	return o, nil
}
func (f *fakeOrganizers) Update(context.Context, *organizerdomain.Organizer) error { return nil }

type fakeEvents struct {
	byID map[string]*eventdomain.Event
}

func (f *fakeEvents) Create(context.Context, *eventdomain.Event) error { return nil }
func (f *fakeEvents) GetByID(_ context.Context, id string) (*eventdomain.Event, error) {
	e, ok := f.byID[id]
	if !ok {
		return nil, eventdomain.ErrEventNotFound
	}
	return e, nil
}
func (f *fakeEvents) GetByOrganizerID(context.Context, string) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *fakeEvents) GetPublished(context.Context) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *fakeEvents) GetPublishedByID(ctx context.Context, id string) (*eventdomain.Event, error) {
	return f.GetByID(ctx, id)
}
func (f *fakeEvents) Update(context.Context, *eventdomain.Event) error { return nil }
func (f *fakeEvents) Delete(context.Context, string) error             { return nil }

type fakeTickets struct {
	created []*ticketdomain.TicketType
}

func (f *fakeTickets) Create(_ context.Context, tt *ticketdomain.TicketType) error {
	f.created = append(f.created, tt)
	return nil
}
func (f *fakeTickets) GetByID(context.Context, string) (*ticketdomain.TicketType, error) {
	return nil, ticketdomain.ErrTicketTypeNotFound
}
func (f *fakeTickets) GetByEventID(context.Context, string) ([]*ticketdomain.TicketType, error) {
	return nil, nil
}
func (f *fakeTickets) Update(context.Context, *ticketdomain.TicketType) error { return nil }
func (f *fakeTickets) Delete(context.Context, string) error                   { return nil }

func owner() *organizerdomain.Organizer {
	return &organizerdomain.Organizer{ID: "org-1", UserID: "user-1", VerificationStatus: organizerdomain.StatusApproved}
}

func ownedEvent() *eventdomain.Event {
	return &eventdomain.Event{
		ID: "event-1", OrganizerID: "org-1", Status: eventdomain.StatusDraft,
		StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour),
	}
}

func validTicket() CreateInput {
	return CreateInput{
		UserID: "user-1", EventID: "event-1", Name: "VIP", Type: string(ticketdomain.TypeVIP),
		Price: 2000, QuantityTotal: 20, MaxPerOrder: 4,
	}
}

func TestCreateTicketTypeUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("creates an active ticket type on the owner's event", func(t *testing.T) {
		tickets := &fakeTickets{}
		got, err := NewCreateUseCase(
			tickets,
			&fakeEvents{byID: map[string]*eventdomain.Event{"event-1": ownedEvent()}},
			&fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": owner()}},
		).Execute(ctx, validTicket())
		if err != nil {
			t.Fatal(err)
		}
		if !got.IsActive || got.Price != 2000 || got.QuantityTotal != 20 || len(tickets.created) != 1 {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("rejects a negative price", func(t *testing.T) {
		tickets := &fakeTickets{}
		input := validTicket()
		input.Price = -1
		_, err := NewCreateUseCase(
			tickets,
			&fakeEvents{byID: map[string]*eventdomain.Event{"event-1": ownedEvent()}},
			&fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": owner()}},
		).Execute(ctx, input)
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v", err)
		}
		if len(tickets.created) != 0 {
			t.Fatal("invalid price must not be saved")
		}
	})

	t.Run("rejects a ticket on another organizer's event", func(t *testing.T) {
		event := ownedEvent()
		event.OrganizerID = "org-2"
		tickets := &fakeTickets{}
		_, err := NewCreateUseCase(
			tickets,
			&fakeEvents{byID: map[string]*eventdomain.Event{"event-1": event}},
			&fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": owner()}},
		).Execute(ctx, validTicket())
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
		if len(tickets.created) != 0 {
			t.Fatal("foreign event must not receive a ticket type")
		}
	})

	t.Run("rejects a missing event", func(t *testing.T) {
		_, err := NewCreateUseCase(
			&fakeTickets{},
			&fakeEvents{byID: map[string]*eventdomain.Event{}},
			&fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": owner()}},
		).Execute(ctx, validTicket())
		if !errors.Is(err, ErrEventNotFound) {
			t.Fatalf("got %v", err)
		}
	})
}
