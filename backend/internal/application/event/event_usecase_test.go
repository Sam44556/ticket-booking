package event

import (
	"context"
	"errors"
	"testing"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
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
	byID    map[string]*eventdomain.Event
	created []*eventdomain.Event
	updated []*eventdomain.Event
}

func (f *fakeEvents) Create(_ context.Context, e *eventdomain.Event) error {
	f.byID[e.ID] = e
	f.created = append(f.created, e)
	return nil
}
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
func (f *fakeEvents) GetPublishedByID(_ context.Context, id string) (*eventdomain.Event, error) {
	return f.GetByID(context.Background(), id)
}
func (f *fakeEvents) Update(_ context.Context, e *eventdomain.Event) error {
	f.byID[e.ID] = e
	f.updated = append(f.updated, e)
	return nil
}
func (f *fakeEvents) Delete(context.Context, string) error { return nil }

func approvedOrg() *organizerdomain.Organizer {
	return &organizerdomain.Organizer{
		ID: "org-1", UserID: "user-1", VerificationStatus: organizerdomain.StatusApproved,
	}
}

func validCreate() CreateInput {
	return CreateInput{
		UserID: "user-1", Title: "Live Night", Category: string(eventdomain.CategoryConcert),
		VenueName: "Hall", StartsAt: time.Now().Add(time.Hour), EndsAt: time.Now().Add(3 * time.Hour),
	}
}

func TestCreateEventUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("creates a draft event for an approved organizer", func(t *testing.T) {
		events := &fakeEvents{byID: map[string]*eventdomain.Event{}}
		got, err := NewCreateUseCase(events, &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": approvedOrg()}}).Execute(ctx, validCreate())
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != eventdomain.StatusDraft || got.OrganizerID != "org-1" || len(events.created) != 1 {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("rejects an organizer who is not approved", func(t *testing.T) {
		org := approvedOrg()
		org.VerificationStatus = organizerdomain.StatusPending
		events := &fakeEvents{byID: map[string]*eventdomain.Event{}}
		_, err := NewCreateUseCase(events, &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": org}}).Execute(ctx, validCreate())
		if !errors.Is(err, ErrOrganizerNotApproved) {
			t.Fatalf("got %v", err)
		}
		if len(events.created) != 0 {
			t.Fatal("unapproved organizer must not create an event")
		}
	})

	t.Run("rejects an end time that is not after the start", func(t *testing.T) {
		input := validCreate()
		input.EndsAt = input.StartsAt
		_, err := NewCreateUseCase(&fakeEvents{byID: map[string]*eventdomain.Event{}}, &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": approvedOrg()}}).Execute(ctx, input)
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestPublishEventUseCase(t *testing.T) {
	ctx := context.Background()
	draftEvent := func() *eventdomain.Event {
		return &eventdomain.Event{
			ID: "event-1", OrganizerID: "org-1", Title: "Live Night",
			Category: eventdomain.CategoryConcert, VenueName: "Hall",
			StartsAt: time.Now().Add(time.Hour), EndsAt: time.Now().Add(2 * time.Hour),
			Status: eventdomain.StatusDraft,
		}
	}

	t.Run("publishes the owner's draft", func(t *testing.T) {
		events := &fakeEvents{byID: map[string]*eventdomain.Event{"event-1": draftEvent()}}
		got, err := NewPublishUseCase(events, &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": approvedOrg()}}).Execute(ctx, "user-1", "event-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != eventdomain.StatusPublished || len(events.updated) != 1 {
			t.Fatalf("%s", got.Status)
		}
	})

	t.Run("rejects another organizer", func(t *testing.T) {
		other := approvedOrg()
		other.ID = "org-2"
		events := &fakeEvents{byID: map[string]*eventdomain.Event{"event-1": draftEvent()}}
		_, err := NewPublishUseCase(events, &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-2": other}}).Execute(ctx, "user-2", "event-1")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
		if events.byID["event-1"].Status != eventdomain.StatusDraft {
			t.Fatal("another organizer must not publish the event")
		}
	})

	t.Run("rejects a missing event", func(t *testing.T) {
		_, err := NewPublishUseCase(&fakeEvents{byID: map[string]*eventdomain.Event{}}, &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": approvedOrg()}}).Execute(ctx, "user-1", "missing")
		if !errors.Is(err, ErrEventNotFound) {
			t.Fatalf("got %v", err)
		}
	})
}
