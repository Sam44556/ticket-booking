package payout

import (
	"strings"
	"testing"
	"time"
)

func validPayout() *Payout {
	return &Payout{
		OrganizerID: "org-1",
		BalanceID:   "bal-1",
		RequestedBy: "user-1",
		Amount:      4000,
		Currency:    "ETB",
		Method:      MethodBankTransfer,
		Status:      StatusPending,
	}
}

func TestPayoutValidate(t *testing.T) {
	if err := validPayout().Validate(); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		mutate func(*Payout)
	}{
		{name: "missing organizer", mutate: func(p *Payout) { p.OrganizerID = " " }},
		{name: "missing balance", mutate: func(p *Payout) { p.BalanceID = "" }},
		{name: "missing requester", mutate: func(p *Payout) { p.RequestedBy = "" }},
		{name: "zero amount", mutate: func(p *Payout) { p.Amount = 0 }},
		{name: "negative amount", mutate: func(p *Payout) { p.Amount = -1 }},
		{name: "missing currency", mutate: func(p *Payout) { p.Currency = "" }},
		{name: "unknown method", mutate: func(p *Payout) { p.Method = "crypto" }},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := validPayout()
			tt.mutate(p)
			if err := p.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestPayoutStateTransitions(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

	approved := validPayout()
	if err := approved.Approve("", now); err == nil {
		t.Fatal("expected admin id error")
	}
	if err := approved.Approve("admin-1", now); err != nil {
		t.Fatal(err)
	}
	if approved.Status != StatusApproved || approved.ReviewedBy != "admin-1" {
		t.Fatalf("unexpected approved payout: %+v", approved)
	}
	if err := approved.Approve("admin-2", now); err == nil || !strings.Contains(err.Error(), "pending") {
		t.Fatalf("expected second approval rejection, got %v", err)
	}

	rejected := validPayout()
	rejected.Status = StatusApproved
	if err := rejected.Reject("admin-1", "no", now); err == nil {
		t.Fatal("approved payout must not be rejected")
	}

	pending := validPayout()
	if err := pending.Reject("admin-1", "missing documents", now); err != nil {
		t.Fatal(err)
	}
	if pending.Status != StatusRejected || pending.AdminNote != "missing documents" {
		t.Fatalf("unexpected rejection: %+v", pending)
	}

	paid := validPayout()
	paid.Status = StatusApproved
	if err := paid.MarkPaid(" ", now); err == nil {
		t.Fatal("expected external reference error")
	}
	if err := paid.MarkPaid("bank-99", now); err != nil {
		t.Fatal(err)
	}
	if paid.Status != StatusPaid || paid.ExternalReference != "bank-99" {
		t.Fatalf("unexpected paid payout: %+v", paid)
	}
	if err := paid.MarkPaid("bank-100", now); err == nil {
		t.Fatal("paid payout must not be paid again")
	}

	failed := validPayout()
	if err := failed.MarkFailed("bank down", now); err == nil {
		t.Fatal("pending payout must not be marked failed")
	}
	failed.Status = StatusApproved
	if err := failed.MarkFailed("bank down", now); err != nil {
		t.Fatal(err)
	}
	if failed.Status != StatusFailed {
		t.Fatalf("expected failed, got %s", failed.Status)
	}
}

func TestOrganizerBalancePayoutMoves(t *testing.T) {
	balance := &OrganizerBalance{
		OrganizerID:     "org-1",
		Currency:        "ETB",
		AvailableAmount: 10000,
	}
	if err := balance.Validate(); err != nil {
		t.Fatal(err)
	}

	if err := balance.ReservePayout(0); err == nil {
		t.Fatal("expected zero amount rejection")
	}
	if err := balance.ReservePayout(10001); err == nil || !strings.Contains(err.Error(), "insufficient") {
		t.Fatalf("expected insufficient balance, got %v", err)
	}
	if balance.AvailableAmount != 10000 || balance.PendingPayoutAmount != 0 {
		t.Fatal("rejected reserve must not move money")
	}

	if err := balance.ReservePayout(4000); err != nil {
		t.Fatal(err)
	}
	if balance.AvailableAmount != 6000 || balance.PendingPayoutAmount != 4000 {
		t.Fatalf("unexpected reserve: %+v", balance)
	}

	if err := balance.ReleasePayout(4001); err == nil {
		t.Fatal("expected insufficient pending balance")
	}
	if err := balance.ReleasePayout(1000); err != nil {
		t.Fatal(err)
	}
	if balance.AvailableAmount != 7000 || balance.PendingPayoutAmount != 3000 {
		t.Fatalf("unexpected release: %+v", balance)
	}

	if err := balance.CompletePayout(3000); err != nil {
		t.Fatal(err)
	}
	if balance.PendingPayoutAmount != 0 || balance.AvailableAmount != 7000 {
		t.Fatalf("completed payout must reduce pending only: %+v", balance)
	}
}
