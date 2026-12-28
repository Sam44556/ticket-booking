package payment

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

func payableBooking() *booking.Booking {
	return &booking.Booking{
		ID:          "b1",
		Status:      booking.StatusPending,
		TotalAmount: 2500,
		CreatedAt:   time.Now(),
	}
}

func TestCreatePaymentUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("uses the stored booking total", func(t *testing.T) {
		payments := newFakePayments()
		bookings := &fakeBookings{byID: map[string]*booking.Booking{"b1": payableBooking()}}
		out, err := NewCreatePaymentUseCase(payments, bookings).Execute(ctx, CreatePaymentInput{
			BookingID:      "b1",
			Method:         payment.MethodOnline,
			IdempotencyKey: "pay-key-1",
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.PaymentID == "" || out.PaymentID == "pay-created" {
			t.Fatalf("expected generated UUID PaymentID, got %q", out.PaymentID)
		}
		if out.Amount != 2500 || out.Status != payment.StatusPending {
			t.Fatalf("%+v", out)
		}
		if len(payments.byID) != 1 {
			t.Fatalf("saved %d payments", len(payments.byID))
		}
	})

	t.Run("returns an existing payment for the same idempotency key", func(t *testing.T) {
		payments := newFakePayments()
		payments.byKey["pay-key-1"] = &payment.Payment{ID: "existing", Amount: 2500, Status: payment.StatusPending, IdempotencyKey: "pay-key-1"}
		out, err := NewCreatePaymentUseCase(payments, &fakeBookings{}).Execute(ctx, CreatePaymentInput{
			BookingID:      "b1",
			Method:         payment.MethodOnline,
			IdempotencyKey: "pay-key-1",
		})
		if err != nil || out.PaymentID != "existing" {
			t.Fatalf("%+v %v", out, err)
		}
		if len(payments.byID) != 0 {
			t.Fatal("duplicate key must not create another payment")
		}
	})

	t.Run("rejects a booking that is not pending", func(t *testing.T) {
		b := payableBooking()
		b.Status = booking.StatusConfirmed
		_, err := NewCreatePaymentUseCase(newFakePayments(), &fakeBookings{byID: map[string]*booking.Booking{"b1": b}}).Execute(ctx, CreatePaymentInput{
			BookingID: "b1", Method: payment.MethodOnline, IdempotencyKey: "k2",
		})
		if !errors.Is(err, ErrBookingNotPayable) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects an expired booking", func(t *testing.T) {
		b := payableBooking()
		b.CreatedAt = time.Now().Add(-20 * time.Minute)
		_, err := NewCreatePaymentUseCase(newFakePayments(), &fakeBookings{byID: map[string]*booking.Booking{"b1": b}}).Execute(ctx, CreatePaymentInput{
			BookingID: "b1", Method: payment.MethodOnline, IdempotencyKey: "k3",
		})
		if !errors.Is(err, ErrBookingExpired) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("rejects an unknown payment method", func(t *testing.T) {
		_, err := NewCreatePaymentUseCase(newFakePayments(), &fakeBookings{byID: map[string]*booking.Booking{"b1": payableBooking()}}).Execute(ctx, CreatePaymentInput{
			BookingID: "b1", Method: "wire", IdempotencyKey: "k4",
		})
		if !errors.Is(err, ErrInvalidPaymentMethod) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestProcessPaymentUseCase(t *testing.T) {
	ctx := context.Background()

	pending := func() *payment.Payment {
		return &payment.Payment{
			ID: "pay-1", BookingID: "b1", Amount: 2500,
			Method: payment.MethodOnline, Status: payment.StatusPending,
		}
	}

	t.Run("completes a successful payment once", func(t *testing.T) {
		payments := newFakePayments()
		payments.byID["pay-1"] = pending()
		tx := &fakePaymentTx{payments: payments}
		out, err := NewProcessPaymentUseCase(
			payments,
			&fakeBookings{byID: map[string]*booking.Booking{"b1": payableBooking()}},
			tx,
			fakeProcessor{ok: true},
		).Execute(ctx, ProcessPaymentInput{PaymentID: "pay-1"})
		if err != nil {
			t.Fatal(err)
		}
		if out.Status != payment.StatusSucceeded || len(tx.completed) != 1 {
			t.Fatalf("%+v completed=%v", out, tx.completed)
		}
	})

	t.Run("records a failed payment without completing the sale", func(t *testing.T) {
		payments := newFakePayments()
		payments.byID["pay-1"] = pending()
		tx := &fakePaymentTx{payments: payments}
		out, err := NewProcessPaymentUseCase(
			payments,
			&fakeBookings{byID: map[string]*booking.Booking{"b1": payableBooking()}},
			tx,
			fakeProcessor{ok: false},
		).Execute(ctx, ProcessPaymentInput{PaymentID: "pay-1"})
		if err != nil {
			t.Fatal(err)
		}
		if out.Status != payment.StatusFailed || len(tx.completed) != 0 {
			t.Fatalf("%+v", out)
		}
	})

	t.Run("rejects a payment that is no longer pending", func(t *testing.T) {
		payments := newFakePayments()
		p := pending()
		p.Status = payment.StatusSucceeded
		payments.byID["pay-1"] = p
		tx := &fakePaymentTx{payments: payments}
		_, err := NewProcessPaymentUseCase(
			payments,
			&fakeBookings{},
			tx,
			fakeProcessor{ok: true},
		).Execute(ctx, ProcessPaymentInput{PaymentID: "pay-1"})
		if !errors.Is(err, ErrPaymentNotPending) {
			t.Fatalf("got %v", err)
		}
		if len(tx.completed) != 0 {
			t.Fatal("already completed payment must not run again")
		}
	})

	t.Run("fails an expired booking before charging", func(t *testing.T) {
		payments := newFakePayments()
		payments.byID["pay-1"] = pending()
		b := payableBooking()
		b.CreatedAt = time.Now().Add(-20 * time.Minute)
		tx := &fakePaymentTx{payments: payments}
		_, err := NewProcessPaymentUseCase(
			payments,
			&fakeBookings{byID: map[string]*booking.Booking{"b1": b}},
			tx,
			fakeProcessor{ok: true},
		).Execute(ctx, ProcessPaymentInput{PaymentID: "pay-1"})
		if !errors.Is(err, ErrBookingExpired) {
			t.Fatalf("got %v", err)
		}
		if payments.byID["pay-1"].Status != payment.StatusFailed || len(tx.completed) != 0 {
			t.Fatal("expired booking must fail the payment without completing it")
		}
	})
}

func TestRefundPaymentUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("refunds a succeeded payment", func(t *testing.T) {
		payments := newFakePayments()
		payments.byID["pay-1"] = &payment.Payment{ID: "pay-1", Status: payment.StatusSucceeded, Amount: 2500, BookingID: "b1", Method: payment.MethodOnline}
		tx := &fakePaymentTx{payments: payments}
		out, err := NewRefundPaymentUseCase(payments, tx).Execute(ctx, RefundPaymentInput{PaymentID: "pay-1"})
		if err != nil {
			t.Fatal(err)
		}
		if out.Status != payment.StatusRefunded || len(tx.refunded) != 1 {
			t.Fatalf("%+v", out)
		}
	})

	t.Run("rejects a pending payment", func(t *testing.T) {
		payments := newFakePayments()
		payments.byID["pay-1"] = &payment.Payment{ID: "pay-1", Status: payment.StatusPending}
		tx := &fakePaymentTx{payments: payments}
		_, err := NewRefundPaymentUseCase(payments, tx).Execute(ctx, RefundPaymentInput{PaymentID: "pay-1"})
		if !errors.Is(err, ErrPaymentNotRefundable) {
			t.Fatalf("got %v", err)
		}
		if len(tx.refunded) != 0 {
			t.Fatal("pending payment must not be refunded")
		}
	})
}
