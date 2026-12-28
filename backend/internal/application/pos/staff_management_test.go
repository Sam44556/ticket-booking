package pos

import (
	"context"
	"errors"
	"testing"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type trackingUsers struct {
	fakeUsers
	created []*userdomain.User
	updated []*userdomain.User
}

func (t *trackingUsers) Create(_ context.Context, u *userdomain.User) error {
	if t.byID == nil {
		t.byID = map[string]*userdomain.User{}
	}
	t.byID[u.ID] = u
	t.created = append(t.created, u)
	return nil
}

func (t *trackingUsers) ExistsByEmail(_ context.Context, email string) (bool, error) {
	for _, u := range t.byID {
		if u.Email == email {
			return true, nil
		}
	}
	return false, nil
}

func (t *trackingUsers) Update(_ context.Context, u *userdomain.User) error {
	t.byID[u.ID] = u
	t.updated = append(t.updated, u)
	return nil
}

type trackingStaff struct {
	fakeStaff
	created []*posdomain.Staff
}

func (t *trackingStaff) Create(_ context.Context, s *posdomain.Staff) error {
	if t.byUserOrg == nil {
		t.byUserOrg = map[string]*posdomain.Staff{}
	}
	t.byUserOrg[staffKey(s.UserID, s.OrganizerID)] = s
	t.created = append(t.created, s)
	return nil
}

func (t *trackingStaff) GetByOrganizerID(_ context.Context, organizerID string) ([]*posdomain.Staff, error) {
	var list []*posdomain.Staff
	for _, s := range t.byUserOrg {
		if s.OrganizerID == organizerID {
			list = append(list, s)
		}
	}
	return list, nil
}

func (t *trackingStaff) UpdateRole(_ context.Context, id string, role posdomain.StaffRole) error {
	for _, s := range t.byUserOrg {
		if s.ID == id {
			s.StaffRole = role
			return nil
		}
	}
	return posdomain.ErrStaffNotFound
}

func TestStaffManagementUseCases(t *testing.T) {
	ctx := context.Background()
	orgs := &fakeOrganizers{
		byUserID: map[string]*organizerdomain.Organizer{
			"org-user-1": {ID: "org-1", UserID: "org-user-1", VerificationStatus: organizerdomain.StatusApproved},
		},
	}
	users := &trackingUsers{fakeUsers: fakeUsers{byID: map[string]*userdomain.User{}}}
	staffRepo := &trackingStaff{fakeStaff: fakeStaff{byUserOrg: map[string]*posdomain.Staff{}}}

	assignUC := NewAssignStaffUseCase(users, orgs, staffRepo)

	t.Run("creates a POS operator account and assigns it to the organizer", func(t *testing.T) {
		detail, err := assignUC.Execute(ctx, AssignStaffInput{
			OrganizerUserID: "org-user-1",
			FullName:        "Cashier One",
			Email:           "pos1@example.com",
			Phone:           "+251911000001",
			Password:        "secret123",
			Role:            posdomain.RolePOSOperator,
		})
		if err != nil {
			t.Fatal(err)
		}
		if detail.Staff.ID == "" || detail.Staff.StaffRole != posdomain.RolePOSOperator {
			t.Fatalf("unexpected staff: %+v", detail.Staff)
		}
		if detail.Email != "pos1@example.com" || len(users.created) != 1 || users.created[0].Role != userdomain.RolePOSOperator {
			t.Fatalf("expected pos_operator user created, got %+v", users.created)
		}
	})

	t.Run("creates a scanner account and lists staff with user details", func(t *testing.T) {
		_, err := assignUC.Execute(ctx, AssignStaffInput{
			OrganizerUserID: "org-user-1",
			FullName:        "Gate Scanner",
			Email:           "scanner1@example.com",
			Phone:           "+251911000002",
			Password:        "secret123",
			Role:            posdomain.RoleScanner,
		})
		if err != nil {
			t.Fatal(err)
		}

		list, err := NewListStaffUseCase(orgs, staffRepo, users).Execute(ctx, "org-user-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 2 {
			t.Fatalf("expected 2 staff members, got %d", len(list))
		}
	})

	t.Run("rejects duplicate email when creating staff", func(t *testing.T) {
		_, err := assignUC.Execute(ctx, AssignStaffInput{
			OrganizerUserID: "org-user-1",
			FullName:        "Duplicate",
			Email:           "pos1@example.com",
			Password:        "secret123",
			Role:            posdomain.RolePOSOperator,
		})
		if !errors.Is(err, ErrEmailAlreadyExists) {
			t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
		}
	})

	t.Run("updates staff role on both assignment and user", func(t *testing.T) {
		targetUserID := users.created[0].ID
		err := NewUpdateStaffRoleUseCase(orgs, staffRepo, users).Execute(ctx, UpdateStaffRoleInput{
			OrganizerUserID: "org-user-1",
			StaffUserID:     targetUserID,
			NewRole:         posdomain.RoleScanner,
		})
		if err != nil {
			t.Fatal(err)
		}
		if users.byID[targetUserID].Role != userdomain.RoleScanner {
			t.Fatalf("expected user role updated to scanner, got %s", users.byID[targetUserID].Role)
		}
	})
}
