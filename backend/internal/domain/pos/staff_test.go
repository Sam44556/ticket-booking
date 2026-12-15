package pos

import (
	"errors"
	"testing"
)

func TestStaffValidateAndCapabilities(t *testing.T) {
	seller := &Staff{
		OrganizerID: "org-1",
		UserID:      "user-1",
		AssignedBy:  "owner-1",
		StaffRole:   RolePOSOperator,
	}
	if err := seller.Validate(); err != nil {
		t.Fatal(err)
	}
	if !seller.CanSellTickets() || seller.CanScanTickets() {
		t.Fatal("POS operator should sell and not scan")
	}

	scanner := &Staff{
		OrganizerID: "org-1",
		UserID:      "user-2",
		AssignedBy:  "owner-1",
		StaffRole:   RoleScanner,
	}
	if !scanner.CanScanTickets() || scanner.CanSellTickets() {
		t.Fatal("scanner should scan and not sell")
	}

	seller.StaffRole = "manager"
	if err := seller.Validate(); !errors.Is(err, ErrInvalidStaffRole) {
		t.Fatalf("expected invalid role, got %v", err)
	}

	seller.StaffRole = RolePOSOperator
	seller.OrganizerID = " "
	if err := seller.Validate(); !errors.Is(err, ErrOrganizerIDRequired) {
		t.Fatalf("expected organizer error, got %v", err)
	}
}
