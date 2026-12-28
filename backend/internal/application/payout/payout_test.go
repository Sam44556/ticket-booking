package payout

import (
	"context"
	"errors"
	"testing"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

func approvedOrganizer() *organizerdomain.Organizer {
	return &organizerdomain.Organizer{
		ID: "org-1", UserID: "user-1", OrganizationName: "Hall",
		ContactEmail: "org@example.com", VerificationStatus: organizerdomain.StatusApproved,
	}
}

func requestInput(amount int64) RequestPayoutInput {
	return RequestPayoutInput{
		OrganizerUserID:    "user-1",
		Amount:             amount,
		Currency:           "ETB",
		Method:             payoutdomain.MethodBankTransfer,
		DestinationDetails: map[string]any{"account": "100200"},
	}
}

func TestGetOrganizerBalanceUseCase(t *testing.T) {
	ctx := context.Background()
	orgs := &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{
		"user-1": approvedOrganizer(),
	}}
	payouts := &fakePayouts{
		balances: map[string]*payoutdomain.OrganizerBalance{
			"org-1|ETB": {
				ID: "balance-1", OrganizerID: "org-1", Currency: "ETB",
				AvailableAmount: 5000, PendingPayoutAmount: 1500,
			},
		},
		transactions: []payoutdomain.BalanceTransaction{
			{Type: payoutdomain.TransactionTicketSaleCredit, Amount: 6000, Currency: "ETB"},
			{Type: payoutdomain.TransactionRefundDebit, Amount: 500, Currency: "ETB"},
			{Type: payoutdomain.TransactionAdjustmentCredit, Amount: 100, Currency: "ETB"},
			{Type: payoutdomain.TransactionAdjustmentDebit, Amount: 50, Currency: "ETB"},
			{Type: payoutdomain.TransactionPayoutPaid, Amount: 1000, Currency: "ETB"},
			{Type: payoutdomain.TransactionTicketSaleCredit, Amount: 2000, Currency: "USD"},
		},
	}
	useCase := NewGetOrganizerBalanceUseCase(orgs, payouts)

	t.Run("returns the organizer's balance and earned total", func(t *testing.T) {
		got, err := useCase.Execute(ctx, "user-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.OrganizerID != "org-1" || got.Currency != "ETB" ||
			got.AvailableAmount != 5000 || got.PendingPayoutAmount != 1500 ||
			got.TotalEarnedAmount != 5550 {
			t.Fatalf("unexpected balance summary: %+v", got)
		}
	})

	t.Run("returns a zero balance when no balance row exists", func(t *testing.T) {
		payoutsWithoutBalance := &fakePayouts{
			balances: map[string]*payoutdomain.OrganizerBalance{},
		}
		got, err := NewGetOrganizerBalanceUseCase(orgs, payoutsWithoutBalance).Execute(ctx, "user-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.AvailableAmount != 0 || got.PendingPayoutAmount != 0 || got.TotalEarnedAmount != 0 {
			t.Fatalf("expected an empty balance, got %+v", got)
		}
	})

	t.Run("returns not found when the user has no organizer profile", func(t *testing.T) {
		_, err := useCase.Execute(ctx, "missing-user")
		if !errors.Is(err, ErrOrganizerNotFound) {
			t.Fatalf("got %v, want %v", err, ErrOrganizerNotFound)
		}
	})

	t.Run("rejects a pending organizer until admin approval", func(t *testing.T) {
		pending := *approvedOrganizer()
		pending.VerificationStatus = organizerdomain.StatusPending
		pendingOrgs := &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": &pending}}
		_, err := NewGetOrganizerBalanceUseCase(pendingOrgs, payouts).Execute(ctx, "user-1")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v, want %v", err, ErrUnauthorized)
		}
	})
}

func TestRequestPayoutUseCase(t *testing.T) {
	ctx := context.Background()

	ready := func(available int64) (*fakeOrganizers, *fakePayouts, *fakePayoutTx) {
		orgs := &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": approvedOrganizer()}}
		payouts := &fakePayouts{byID: map[string]*payoutdomain.Payout{}, balances: map[string]*payoutdomain.OrganizerBalance{
			"org-1|ETB": {ID: "bal-1", OrganizerID: "org-1", Currency: "ETB", AvailableAmount: available},
		}}
		return orgs, payouts, &fakePayoutTx{}
	}

	t.Run("requests a payout within the available balance", func(t *testing.T) {
		orgs, payouts, tx := ready(5000)
		got, err := NewRequestPayoutUseCase(orgs, payouts, tx, fakeRefs{}).Execute(ctx, requestInput(2000))
		if err != nil {
			t.Fatal(err)
		}
		if got.Amount != 2000 || got.Status != payoutdomain.StatusPending || got.BalanceID != "bal-1" {
			t.Fatalf("%+v", got)
		}
		if len(tx.requested) != 1 {
			t.Fatal("expected the balance reservation to be requested")
		}
	})

	t.Run("rejects an amount above the available balance", func(t *testing.T) {
		orgs, payouts, tx := ready(500)
		_, err := NewRequestPayoutUseCase(orgs, payouts, tx, fakeRefs{}).Execute(ctx, requestInput(2000))
		if !errors.Is(err, ErrInsufficientBalance) {
			t.Fatalf("got %v", err)
		}
		if len(tx.requested) != 0 {
			t.Fatal("over-balance request must not reserve funds")
		}
	})

	t.Run("rejects a zero amount", func(t *testing.T) {
		orgs, payouts, tx := ready(5000)
		_, err := NewRequestPayoutUseCase(orgs, payouts, tx, fakeRefs{}).Execute(ctx, requestInput(0))
		if !errors.Is(err, ErrInvalidPayout) {
			t.Fatalf("got %v", err)
		}
		if len(tx.requested) != 0 {
			t.Fatal("zero payout must not be stored")
		}
	})

	t.Run("rejects an organizer who is not approved", func(t *testing.T) {
		org := approvedOrganizer()
		org.VerificationStatus = organizerdomain.StatusPending
		orgs := &fakeOrganizers{byUser: map[string]*organizerdomain.Organizer{"user-1": org}}
		tx := &fakePayoutTx{}
		_, err := NewRequestPayoutUseCase(orgs, &fakePayouts{}, tx, fakeRefs{}).Execute(ctx, requestInput(100))
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestPayoutReviewUseCases(t *testing.T) {
	ctx := context.Background()
	admin := &userdomain.User{ID: "admin-1", Role: userdomain.RoleAdmin}
	payout := &payoutdomain.Payout{ID: "po-1", Status: payoutdomain.StatusPending, Amount: 1000, Currency: "ETB"}

	t.Run("admin approves a pending payout", func(t *testing.T) {
		users := &fakeUsers{byID: map[string]*userdomain.User{"admin-1": admin}}
		store := &fakePayouts{byID: map[string]*payoutdomain.Payout{"po-1": payout}}
		tx := &fakePayoutTx{}
		got, err := NewApprovePayoutUseCase(users, store, tx).Execute(ctx, "admin-1", "po-1")
		if err != nil || got.ID != "po-1" || len(tx.approved) != 1 {
			t.Fatalf("%+v %v approved=%v", got, err, tx.approved)
		}
	})

	t.Run("organizer cannot approve a payout", func(t *testing.T) {
		users := &fakeUsers{byID: map[string]*userdomain.User{
			"user-1": {ID: "user-1", Role: userdomain.RoleOrganizer},
		}}
		tx := &fakePayoutTx{}
		_, err := NewApprovePayoutUseCase(users, &fakePayouts{byID: map[string]*payoutdomain.Payout{"po-1": payout}}, tx).Execute(ctx, "user-1", "po-1")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
		if len(tx.approved) != 0 {
			t.Fatal("non-admin must not approve")
		}
	})

	t.Run("reject requires a note and an admin", func(t *testing.T) {
		users := &fakeUsers{byID: map[string]*userdomain.User{"admin-1": admin}}
		store := &fakePayouts{byID: map[string]*payoutdomain.Payout{"po-1": payout}}
		tx := &fakePayoutTx{}
		_, err := NewRejectPayoutUseCase(users, store, tx).Execute(ctx, RejectPayoutInput{
			AdminUserID: "admin-1", PayoutID: "po-1", AdminNote: "   ",
		})
		if !errors.Is(err, ErrInvalidPayout) {
			t.Fatalf("got %v", err)
		}
		got, err := NewRejectPayoutUseCase(users, store, tx).Execute(ctx, RejectPayoutInput{
			AdminUserID: "admin-1", PayoutID: "po-1", AdminNote: "bank mismatch",
		})
		if err != nil || got.ID != "po-1" || len(tx.rejected) != 1 {
			t.Fatalf("%+v %v", got, err)
		}
	})

	t.Run("mark paid requires an external reference", func(t *testing.T) {
		users := &fakeUsers{byID: map[string]*userdomain.User{"admin-1": admin}}
		store := &fakePayouts{byID: map[string]*payoutdomain.Payout{"po-1": payout}}
		tx := &fakePayoutTx{}
		_, err := NewMarkPayoutPaidUseCase(users, store, tx).Execute(ctx, MarkPayoutPaidInput{
			AdminUserID: "admin-1", PayoutID: "po-1",
		})
		if !errors.Is(err, ErrInvalidPayout) {
			t.Fatalf("got %v", err)
		}
		_, err = NewMarkPayoutPaidUseCase(users, store, tx).Execute(ctx, MarkPayoutPaidInput{
			AdminUserID: "admin-1", PayoutID: "po-1", ExternalReference: "BANK-9",
		})
		if err != nil || len(tx.paid) != 1 {
			t.Fatalf("%v paid=%v", err, tx.paid)
		}
	})

	t.Run("mark failed requires a note", func(t *testing.T) {
		users := &fakeUsers{byID: map[string]*userdomain.User{"admin-1": admin}}
		store := &fakePayouts{byID: map[string]*payoutdomain.Payout{"po-1": payout}}
		tx := &fakePayoutTx{}
		_, err := NewMarkPayoutFailedUseCase(users, store, tx).Execute(ctx, MarkPayoutFailedInput{
			AdminUserID: "admin-1", PayoutID: "po-1", AdminNote: "transfer bounced",
		})
		if err != nil || len(tx.failed) != 1 {
			t.Fatalf("%v failed=%v", err, tx.failed)
		}
	})

	t.Run("missing payout is not reviewed", func(t *testing.T) {
		users := &fakeUsers{byID: map[string]*userdomain.User{"admin-1": admin}}
		tx := &fakePayoutTx{}
		_, err := NewApprovePayoutUseCase(users, &fakePayouts{byID: map[string]*payoutdomain.Payout{}}, tx).Execute(ctx, "admin-1", "missing")
		if !errors.Is(err, ErrPayoutNotFound) {
			t.Fatalf("got %v", err)
		}
		if len(tx.approved) != 0 {
			t.Fatal("missing payout must not be approved")
		}
	})
}
