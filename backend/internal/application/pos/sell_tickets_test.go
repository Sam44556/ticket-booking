package pos

import (
	"context"
	"errors"
	"testing"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

func saleFixture() (*fakeUsers, *fakeOrganizers, *fakeEvents, *fakeStaff, SellTicketsInput) {
	users := &fakeUsers{byID: map[string]*userdomain.User{
		"pos-1": {ID: "pos-1", Role: userdomain.RolePOSOperator, IsActive: true},
	}}
	orgs := &fakeOrganizers{byID: map[string]*organizerdomain.Organizer{
		"org-1": {ID: "org-1", VerificationStatus: organizerdomain.StatusApproved},
	}}
	events := &fakeEvents{byID: map[string]*eventdomain.Event{
		"event-1": {
			ID: "event-1", OrganizerID: "org-1", Status: eventdomain.StatusPublished,
			StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour),
		},
	}}
	staff := &fakeStaff{byUserOrg: map[string]*posdomain.Staff{
		staffKey("pos-1", "org-1"): {UserID: "pos-1", OrganizerID: "org-1", StaffRole: posdomain.RolePOSOperator},
	}}
	input := SellTicketsInput{
		SoldByUserID: "pos-1",
		EventID:      "event-1",
		BuyerName:    "Walk-in",
		BuyerEmail:   "walkin@example.com",
		BuyerPhone:   "0911222333",
		Items:        []CashSaleItem{{TicketTypeID: "tt-1", Quantity: 2}},
	}
	return users, orgs, events, staff, input
}

func TestSellTicketsUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("records a cash sale for an assigned operator", func(t *testing.T) {
		users, orgs, events, staff, input := saleFixture()
		tx := &fakeSaleTx{}
		_, err := NewSellTicketsUseCase(users, orgs, events, staff, tx, fakeRefs{value: "CASH-99"}).Execute(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		if len(tx.commands) != 1 {
			t.Fatal("expected one cash sale")
		}
		cmd := tx.commands[0]
		if cmd.SoldByUserID != "pos-1" || cmd.CashReference != "CASH-99" || cmd.Items[0].Quantity != 2 {
			t.Fatalf("%+v", cmd)
		}
	})

	t.Run("rejects a non-positive quantity", func(t *testing.T) {
		users, orgs, events, staff, input := saleFixture()
		input.Items[0].Quantity = 0
		tx := &fakeSaleTx{}
		_, err := NewSellTicketsUseCase(users, orgs, events, staff, tx, fakeRefs{}).Execute(ctx, input)
		if !errors.Is(err, ErrInvalidSale) {
			t.Fatalf("got %v", err)
		}
		if len(tx.commands) != 0 {
			t.Fatal("invalid sale must not be recorded")
		}
	})

	t.Run("rejects a scanner who cannot sell", func(t *testing.T) {
		users, orgs, events, staff, input := saleFixture()
		staff.byUserOrg[staffKey("pos-1", "org-1")].StaffRole = posdomain.RoleScanner
		tx := &fakeSaleTx{}
		_, err := NewSellTicketsUseCase(users, orgs, events, staff, tx, fakeRefs{}).Execute(ctx, input)
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
		if len(tx.commands) != 0 {
			t.Fatal("scanner must not complete a sale")
		}
	})

	t.Run("rejects a cancelled event", func(t *testing.T) {
		users, orgs, events, staff, input := saleFixture()
		events.byID["event-1"].Status = eventdomain.StatusCancelled
		tx := &fakeSaleTx{}
		_, err := NewSellTicketsUseCase(users, orgs, events, staff, tx, fakeRefs{}).Execute(ctx, input)
		if !errors.Is(err, ErrInvalidSale) {
			t.Fatalf("got %v", err)
		}
		if len(tx.commands) != 0 {
			t.Fatal("cancelled event must not be sold")
		}
	})

	t.Run("wraps an unexpected sale failure", func(t *testing.T) {
		users, orgs, events, staff, input := saleFixture()
		tx := &fakeSaleTx{err: errors.New("inventory locked")}
		_, err := NewSellTicketsUseCase(users, orgs, events, staff, tx, fakeRefs{}).Execute(ctx, input)
		if !errors.Is(err, ErrCashSaleFailed) {
			t.Fatalf("got %v", err)
		}
	})
}
