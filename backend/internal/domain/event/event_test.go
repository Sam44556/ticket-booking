package event

import (
	"errors"
	"testing"
	"time"
)

func validEvent() *Event {
	return &Event{
		OrganizerID: "org-1",
		Title:       "Addis Jazz Night",
		Category:    CategoryConcert,
		VenueName:   "Millennium Hall",
		StartsAt:    time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC),
		EndsAt:      time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC),
		Status:      StatusDraft,
	}
}

func TestEventValidate(t *testing.T) {
	if err := validEvent().Validate(); err != nil {
		t.Fatal(err)
	}

	missingTitle := validEvent()
	missingTitle.Title = ""
	if err := missingTitle.Validate(); !errors.Is(err, ErrTitleRequired) {
		t.Fatalf("expected title error, got %v", err)
	}

	badDates := validEvent()
	badDates.EndsAt = badDates.StartsAt
	if err := badDates.Validate(); !errors.Is(err, ErrInvalidEventDate) {
		t.Fatalf("expected date error, got %v", err)
	}

	badCategory := validEvent()
	badCategory.Category = "festival"
	if err := badCategory.Validate(); !errors.Is(err, ErrInvalidCategory) {
		t.Fatalf("expected category error, got %v", err)
	}
}

func TestEventPublishAndCancel(t *testing.T) {
	draft := validEvent()
	if err := draft.Publish(); err != nil {
		t.Fatal(err)
	}
	if !draft.CanSellTickets() || !draft.IsPublished() {
		t.Fatal("published event should accept ticket sales")
	}
	if err := draft.Publish(); !errors.Is(err, ErrEventCannotBePublished) {
		t.Fatalf("expected second publish rejection, got %v", err)
	}

	if err := draft.Cancel(); err != nil {
		t.Fatal(err)
	}
	if draft.CanSellTickets() || !draft.IsCancelled() {
		t.Fatal("cancelled event must not sell tickets")
	}
	if err := draft.Cancel(); !errors.Is(err, ErrEventCannotBeCancelled) {
		t.Fatalf("expected second cancel rejection, got %v", err)
	}
	if err := draft.Publish(); !errors.Is(err, ErrEventCannotBePublished) {
		t.Fatalf("cancelled event must not be published, got %v", err)
	}

	anotherDraft := validEvent()
	if err := anotherDraft.Cancel(); err != nil {
		t.Fatal(err)
	}
}
