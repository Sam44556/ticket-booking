package checkin

import (
	"context"
	"errors"
	"testing"
	"time"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
)

type fakeTickets struct {
	byQR map[string]*TicketForCheckIn
}

func (f *fakeTickets) GetTicketForCheckIn(_ context.Context, qr string) (*TicketForCheckIn, error) {
	ticket, ok := f.byQR[qr]
	if !ok {
		return nil, errors.New("missing")
	}
	return ticket, nil
}

type fakeStaff struct {
	byUserOrg map[string]*posdomain.Staff
}

func (f *fakeStaff) Create(context.Context, *posdomain.Staff) error { return nil }
func (f *fakeStaff) GetByID(context.Context, string) (*posdomain.Staff, error) {
	return nil, posdomain.ErrStaffNotFound
}
func (f *fakeStaff) GetByUserAndOrganizer(_ context.Context, userID, organizerID string) (*posdomain.Staff, error) {
	s, ok := f.byUserOrg[userID+"|"+organizerID]
	if !ok {
		return nil, posdomain.ErrStaffNotFound
	}
	return s, nil
}
func (f *fakeStaff) GetByOrganizerID(context.Context, string) ([]*posdomain.Staff, error) {
	return nil, nil
}
func (f *fakeStaff) UpdateRole(context.Context, string, posdomain.StaffRole) error { return nil }
func (f *fakeStaff) Delete(context.Context, string) error                          { return nil }

type fakeCheckInTx struct {
	calls  int
	err    error
	result *checkindomain.CheckIn
}

func (f *fakeCheckInTx) CheckInTicket(_ context.Context, ticketID, scannerUserID, notes string, now time.Time) (*checkindomain.CheckIn, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if f.result != nil {
		return f.result, nil
	}
	return &checkindomain.CheckIn{
		ID: "ci-1", TicketID: ticketID, ScannerUserID: scannerUserID, Notes: notes, CheckedInAt: now,
	}, nil
}

func TestScanTicketUseCase(t *testing.T) {
	ctx := context.Background()
	tickets := &fakeTickets{byQR: map[string]*TicketForCheckIn{
		"QR-1": {ID: "ticket-1", OrganizerID: "org-1", Status: "valid"},
	}}
	staff := &fakeStaff{byUserOrg: map[string]*posdomain.Staff{
		"scan-1|org-1": {UserID: "scan-1", OrganizerID: "org-1", StaffRole: posdomain.RoleScanner},
	}}

	t.Run("checks in a valid ticket", func(t *testing.T) {
		tx := &fakeCheckInTx{}
		got, err := NewScanTicketUseCase(tickets, staff, tx).Execute(ctx, ScanTicketInput{
			QRCode: "QR-1", ScannerUserID: "scan-1",
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.TicketID != "ticket-1" || tx.calls != 1 {
			t.Fatalf("%+v calls=%d", got, tx.calls)
		}
	})

	t.Run("rejects an unknown QR code", func(t *testing.T) {
		tx := &fakeCheckInTx{}
		_, err := NewScanTicketUseCase(tickets, staff, tx).Execute(ctx, ScanTicketInput{
			QRCode: "missing", ScannerUserID: "scan-1",
		})
		if !errors.Is(err, ErrTicketNotFound) {
			t.Fatalf("got %v", err)
		}
		if tx.calls != 0 {
			t.Fatal("unknown ticket must not be checked in")
		}
	})

	t.Run("rejects a ticket that is not valid", func(t *testing.T) {
		bad := &fakeTickets{byQR: map[string]*TicketForCheckIn{
			"QR-1": {ID: "ticket-1", OrganizerID: "org-1", Status: "used"},
		}}
		tx := &fakeCheckInTx{}
		_, err := NewScanTicketUseCase(bad, staff, tx).Execute(ctx, ScanTicketInput{
			QRCode: "QR-1", ScannerUserID: "scan-1",
		})
		if !errors.Is(err, ErrTicketNotValid) {
			t.Fatalf("got %v", err)
		}
		if tx.calls != 0 {
			t.Fatal("used ticket must not be checked in again")
		}
	})

	t.Run("returns already used when the transaction detects a duplicate", func(t *testing.T) {
		tx := &fakeCheckInTx{err: ErrTicketAlreadyUsed}
		_, err := NewScanTicketUseCase(tickets, staff, tx).Execute(ctx, ScanTicketInput{
			QRCode: "QR-1", ScannerUserID: "scan-1",
		})
		if !errors.Is(err, ErrTicketAlreadyUsed) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects a POS operator who cannot scan", func(t *testing.T) {
		sellers := &fakeStaff{byUserOrg: map[string]*posdomain.Staff{
			"scan-1|org-1": {StaffRole: posdomain.RolePOSOperator},
		}}
		tx := &fakeCheckInTx{}
		_, err := NewScanTicketUseCase(tickets, sellers, tx).Execute(ctx, ScanTicketInput{
			QRCode: "QR-1", ScannerUserID: "scan-1",
		})
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
		if tx.calls != 0 {
			t.Fatal("POS operator must not check in tickets")
		}
	})

	t.Run("rejects a scanner assigned to another organizer", func(t *testing.T) {
		tx := &fakeCheckInTx{}
		_, err := NewScanTicketUseCase(tickets, &fakeStaff{byUserOrg: map[string]*posdomain.Staff{}}, tx).Execute(ctx, ScanTicketInput{
			QRCode: "QR-1", ScannerUserID: "scan-1",
		})
		if !errors.Is(err, ErrStaffNotFound) {
			t.Fatalf("got %v", err)
		}
		if tx.calls != 0 {
			t.Fatal("unassigned scanner must not check in")
		}
	})
}
