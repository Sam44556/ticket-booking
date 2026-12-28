package organizer

import (
	"context"
	"errors"
	"testing"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type fakeUsers struct{ byID map[string]*user.User }

func (f *fakeUsers) Create(context.Context, *user.User) error { return nil }
func (f *fakeUsers) GetByID(_ context.Context, id string) (*user.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	return u, nil
}
func (f *fakeUsers) GetByEmail(context.Context, string) (*user.User, error) {
	return nil, user.ErrUserNotFound
}
func (f *fakeUsers) Update(context.Context, *user.User) error { return nil }
func (f *fakeUsers) ExistsByEmail(context.Context, string) (bool, error) {
	return false, nil
}

type fakeOrganizers struct {
	byID   map[string]*organizer.Organizer
	byUser map[string]*organizer.Organizer
	saved  []*organizer.Organizer
}

func newFakeOrganizers() *fakeOrganizers {
	return &fakeOrganizers{
		byID:   map[string]*organizer.Organizer{},
		byUser: map[string]*organizer.Organizer{},
	}
}

func (f *fakeOrganizers) Create(_ context.Context, o *organizer.Organizer) error {
	f.byID[o.ID] = o
	f.byUser[o.UserID] = o
	f.saved = append(f.saved, o)
	return nil
}
func (f *fakeOrganizers) GetByID(_ context.Context, id string) (*organizer.Organizer, error) {
	o, ok := f.byID[id]
	if !ok {
		return nil, organizer.ErrOrganizerNotFound
	}
	return o, nil
}
func (f *fakeOrganizers) GetByUserID(_ context.Context, userID string) (*organizer.Organizer, error) {
	o, ok := f.byUser[userID]
	if !ok {
		return nil, organizer.ErrOrganizerNotFound
	}
	return o, nil
}
func (f *fakeOrganizers) Update(_ context.Context, o *organizer.Organizer) error {
	f.byID[o.ID] = o
	f.saved = append(f.saved, o)
	return nil
}
func (f *fakeOrganizers) ListByVerificationStatus(_ context.Context, status organizer.VerificationStatus) ([]*organizer.Organizer, error) {
	results := make([]*organizer.Organizer, 0)
	for _, org := range f.byID {
		if org.VerificationStatus == status {
			results = append(results, org)
		}
	}
	return results, nil
}

func TestRegisterOrganizerUseCase(t *testing.T) {
	ctx := context.Background()
	users := &fakeUsers{byID: map[string]*user.User{"user-1": {ID: "user-1", Role: user.RoleCustomer}}}

	t.Run("registers a pending organizer", func(t *testing.T) {
		orgs := newFakeOrganizers()
		got, err := NewRegisterUseCase(orgs, users).Execute(ctx, RegisterInput{
			UserID: "user-1", OrganizationName: "Hall", ContactEmail: "hall@example.com",
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.VerificationStatus != organizer.StatusPending || len(orgs.saved) != 1 {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("rejects a second organizer for the same user", func(t *testing.T) {
		orgs := newFakeOrganizers()
		orgs.byUser["user-1"] = &organizer.Organizer{ID: "org-1", UserID: "user-1"}
		_, err := NewRegisterUseCase(orgs, users).Execute(ctx, RegisterInput{
			UserID: "user-1", OrganizationName: "Hall", ContactEmail: "hall@example.com",
		})
		if !errors.Is(err, ErrOrganizerAlreadyExists) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects a missing user", func(t *testing.T) {
		_, err := NewRegisterUseCase(newFakeOrganizers(), &fakeUsers{byID: map[string]*user.User{}}).Execute(ctx, RegisterInput{
			UserID: "missing", OrganizationName: "Hall", ContactEmail: "hall@example.com",
		})
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects a blank organization name", func(t *testing.T) {
		_, err := NewRegisterUseCase(newFakeOrganizers(), users).Execute(ctx, RegisterInput{
			UserID: "user-1", ContactEmail: "hall@example.com",
		})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestApproveOrganizerUseCase(t *testing.T) {
	ctx := context.Background()
	pendingOrganizer := func() *organizer.Organizer {
		return &organizer.Organizer{
			ID: "org-1", UserID: "user-1", OrganizationName: "Hall",
			ContactEmail: "hall@example.com", VerificationStatus: organizer.StatusPending,
		}
	}

	t.Run("admin approves a pending organizer", func(t *testing.T) {
		orgs := newFakeOrganizers()
		orgs.byID["org-1"] = pendingOrganizer()
		applicant := &user.User{ID: "user-1", Role: user.RoleCustomer}
		users := &fakeUsers{byID: map[string]*user.User{
			"admin-1": {ID: "admin-1", Role: user.RoleAdmin},
			"user-1":  applicant,
		}}
		got, err := NewApproveUseCase(orgs, users).Execute(ctx, "admin-1", "org-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.VerificationStatus != organizer.StatusApproved || applicant.Role != user.RoleOrganizer || !applicant.IsActive {
			t.Fatalf("organizer=%s userRole=%s isActive=%v", got.VerificationStatus, applicant.Role, applicant.IsActive)
		}
	})

	t.Run("customer cannot approve an organizer", func(t *testing.T) {
		orgs := newFakeOrganizers()
		orgs.byID["org-1"] = pendingOrganizer()
		users := &fakeUsers{byID: map[string]*user.User{"user-2": {ID: "user-2", Role: user.RoleCustomer}}}
		_, err := NewApproveUseCase(orgs, users).Execute(ctx, "user-2", "org-1")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}

		if orgs.byID["org-1"].VerificationStatus != organizer.StatusPending {
			t.Fatal("unauthorized review must not change status")
		}
	})

	t.Run("cannot approve an organizer twice", func(t *testing.T) {
		reviewed := *pendingOrganizer()
		reviewed.VerificationStatus = organizer.StatusApproved
		orgs := newFakeOrganizers()
		orgs.byID["org-1"] = &reviewed
		users := &fakeUsers{byID: map[string]*user.User{"admin-1": {ID: "admin-1", Role: user.RoleAdmin}}}
		_, err := NewApproveUseCase(orgs, users).Execute(ctx, "admin-1", "org-1")
		if !errors.Is(err, organizer.ErrOrganizerAlreadyReviewed) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestListPendingOrganizersUseCase(t *testing.T) {
	orgs := newFakeOrganizers()
	pending := &organizer.Organizer{ID: "org-pending", VerificationStatus: organizer.StatusPending}
	orgs.byID[pending.ID] = pending
	orgs.byID["org-approved"] = &organizer.Organizer{ID: "org-approved", VerificationStatus: organizer.StatusApproved}
	users := &fakeUsers{byID: map[string]*user.User{
		"admin-1": {ID: "admin-1", Role: user.RoleAdmin},
		"user-1":  {ID: "user-1", Role: user.RoleCustomer},
	}}
	useCase := NewListPendingUseCase(orgs, users)

	got, err := useCase.Execute(context.Background(), "admin-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != pending.ID {
		t.Fatalf("unexpected pending organizers: %+v", got)
	}

	if _, err := useCase.Execute(context.Background(), "user-1"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected unauthorized error, got %v", err)
	}
}
