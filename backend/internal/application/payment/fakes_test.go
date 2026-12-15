package payment

import (
	"context"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type fakePayments struct {
	byID  map[string]*payment.Payment
	byKey map[string]*payment.Payment
}

func newFakePayments() *fakePayments {
	return &fakePayments{
		byID:  map[string]*payment.Payment{},
		byKey: map[string]*payment.Payment{},
	}
}

func (f *fakePayments) Create(_ context.Context, p *payment.Payment) error {
	if p.ID == "" {
		p.ID = "pay-created"
	}
	f.byID[p.ID] = p
	if p.IdempotencyKey != "" {
		f.byKey[p.IdempotencyKey] = p
	}
	return nil
}

func (f *fakePayments) GetByID(_ context.Context, id string) (*payment.Payment, error) {
	p, ok := f.byID[id]
	if !ok {
		return nil, payment.ErrPaymentNotFound
	}
	return p, nil
}

func (f *fakePayments) GetByBookingID(context.Context, string) ([]*payment.Payment, error) {
	return nil, nil
}

func (f *fakePayments) GetByIdempotencyKey(_ context.Context, key string) (*payment.Payment, error) {
	p, ok := f.byKey[key]
	if !ok {
		return nil, payment.ErrPaymentNotFound
	}
	return p, nil
}

func (f *fakePayments) GetSuccessfulByBookingID(context.Context, string) (*payment.Payment, error) {
	return nil, payment.ErrPaymentNotFound
}

func (f *fakePayments) Update(_ context.Context, p *payment.Payment) error {
	f.byID[p.ID] = p
	return nil
}

type fakeBookings struct {
	byID map[string]*booking.Booking
}

func (f *fakeBookings) Create(context.Context, *booking.Booking) error { return nil }
func (f *fakeBookings) GetByID(_ context.Context, id string) (*booking.Booking, error) {
	b, ok := f.byID[id]
	if !ok {
		return nil, booking.ErrBookingNotFound
	}
	return b, nil
}
func (f *fakeBookings) GetByReference(context.Context, string) (*booking.Booking, error) {
	return nil, booking.ErrBookingNotFound
}
func (f *fakeBookings) GetByUserID(context.Context, string) ([]*booking.Booking, error) {
	return nil, nil
}
func (f *fakeBookings) GetByIdempotencyKey(context.Context, string) (*booking.Booking, error) {
	return nil, booking.ErrBookingNotFound
}
func (f *fakeBookings) Update(context.Context, *booking.Booking) error { return nil }

type fakePaymentTx struct {
	completed []string
	refunded  []string
	err       error
	payments  *fakePayments
}

func (f *fakePaymentTx) CompleteSuccessfulPayment(_ context.Context, paymentID string) error {
	if f.err != nil {
		return f.err
	}
	f.completed = append(f.completed, paymentID)
	if p, ok := f.payments.byID[paymentID]; ok {
		p.Status = payment.StatusSucceeded
	}
	return nil
}

func (f *fakePaymentTx) CompleteRefund(_ context.Context, paymentID string) error {
	if f.err != nil {
		return f.err
	}
	f.refunded = append(f.refunded, paymentID)
	if p, ok := f.payments.byID[paymentID]; ok {
		p.Status = payment.StatusRefunded
	}
	return nil
}

type fakeProcessor struct {
	ok  bool
	err error
}

func (f fakeProcessor) Process(context.Context, int64, payment.Method) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.ok, nil
}
