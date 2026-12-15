package organizer

import (
	"errors"
	"testing"
)

func validOrganizer() *Organizer {
	return &Organizer{
		UserID:             "user-1",
		OrganizationName:   "Brothers Events",
		ContactEmail:       "events@example.com",
		VerificationStatus: StatusPending,
	}
}

func TestOrganizerReviewRules(t *testing.T) {
	pending := validOrganizer()
	if pending.CanManageEvents() {
		t.Fatal("pending organizer must not manage events")
	}
	if err := pending.Approve(); err != nil {
		t.Fatal(err)
	}
	if !pending.CanManageEvents() || pending.VerificationStatus != StatusApproved {
		t.Fatal("approved organizer should manage events")
	}
	if err := pending.Reject(); !errors.Is(err, ErrOrganizerAlreadyReviewed) {
		t.Fatalf("expected already reviewed, got %v", err)
	}

	rejected := validOrganizer()
	if err := rejected.Reject(); err != nil {
		t.Fatal(err)
	}
	if rejected.CanManageEvents() {
		t.Fatal("rejected organizer must not manage events")
	}
	if err := rejected.Approve(); !errors.Is(err, ErrOrganizerAlreadyReviewed) {
		t.Fatalf("expected already reviewed, got %v", err)
	}
}

func TestOrganizerValidate(t *testing.T) {
	if err := validOrganizer().Validate(); err != nil {
		t.Fatal(err)
	}

	missingName := validOrganizer()
	missingName.OrganizationName = ""
	if err := missingName.Validate(); !errors.Is(err, ErrOrganizationNameRequired) {
		t.Fatalf("expected name error, got %v", err)
	}

	badStatus := validOrganizer()
	badStatus.VerificationStatus = "suspended"
	if err := badStatus.Validate(); !errors.Is(err, ErrInvalidVerificationStatus) {
		t.Fatalf("expected status error, got %v", err)
	}
}
