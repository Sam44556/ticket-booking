package payment

import (
	"errors"
	"testing"
	"time"
)

func validPayment() *Payment {
	return &Payment{
		BookingID: "booking-1",
		Method:    MethodOnline,
		Status:    StatusPending,
		Amount:    5000,
	}
}

func TestPaymentValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Payment)
		wantErr error
	}{
		{name: "valid online payment", mutate: func(*Payment) {}},
		{name: "missing booking", mutate: func(p *Payment) { p.BookingID = "" }, wantErr: ErrBookingIDRequired},
		{name: "unknown method", mutate: func(p *Payment) { p.Method = "card" }, wantErr: ErrInvalidPaymentMethod},
		{name: "unknown status", mutate: func(p *Payment) { p.Status = "held" }, wantErr: ErrInvalidPaymentStatus},
		{name: "zero amount", mutate: func(p *Payment) { p.Amount = 0 }, wantErr: ErrInvalidPaymentAmount},
		{name: "negative amount", mutate: func(p *Payment) { p.Amount = -10 }, wantErr: ErrInvalidPaymentAmount},
		{name: "cash without operator", mutate: func(p *Payment) { p.Method = MethodCash }, wantErr: ErrPOSOperatorRequired},
		{name: "online with operator", mutate: func(p *Payment) { p.ProcessedByUserID = "pos-1" }, wantErr: ErrInvalidPaymentMethod},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validPayment()
			tt.mutate(p)
			if err := p.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}

	cash := validPayment()
	cash.Method = MethodCash
	cash.ProcessedByUserID = "pos-1"
	if err := cash.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestPaymentStatusTransitions(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	pending := validPayment()
	if err := pending.Succeed("  ", now); !errors.Is(err, ErrProviderReferenceRequired) {
		t.Fatalf("expected provider reference error, got %v", err)
	}
	if pending.Status != StatusPending {
		t.Fatal("failed succeed must leave payment pending")
	}

	if err := pending.Succeed("pay-ref-1", now); err != nil {
		t.Fatal(err)
	}
	if !pending.IsSuccessful() || pending.ProviderReference != "pay-ref-1" {
		t.Fatalf("unexpected success state: %+v", pending)
	}
	if err := pending.Succeed("pay-ref-2", now); !errors.Is(err, ErrPaymentCannotBeSucceeded) {
		t.Fatalf("expected duplicate success rejection, got %v", err)
	}
	if err := pending.Fail(now); !errors.Is(err, ErrPaymentCannotBeFailed) {
		t.Fatalf("expected fail rejection, got %v", err)
	}

	if err := pending.Refund(now); err != nil {
		t.Fatal(err)
	}
	if !pending.IsRefunded() {
		t.Fatal("expected refunded status")
	}
	if err := pending.Refund(now); !errors.Is(err, ErrPaymentCannotBeRefunded) {
		t.Fatalf("expected second refund rejection, got %v", err)
	}

	failed := validPayment()
	if err := failed.Fail(now); err != nil {
		t.Fatal(err)
	}
	if !failed.IsFailed() {
		t.Fatal("expected failed status")
	}
	if err := failed.Refund(now); !errors.Is(err, ErrPaymentCannotBeRefunded) {
		t.Fatalf("failed payment must not be refunded, got %v", err)
	}
}
