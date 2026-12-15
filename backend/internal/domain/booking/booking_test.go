package booking

import (
	"errors"
	"testing"
	"time"
)

func validBooking() *Booking {
	return &Booking{
		EventID:      "event-1",
		BuyerName:    "Ada Lovelace",
		BuyerEmail:   "ada@example.com",
		BuyerPhone:   "0911000000",
		SalesChannel: ChannelOnline,
		Items: []BookingItem{{
			EventID:      "event-1",
			TicketTypeID: "ticket-1",
			Quantity:     2,
			UnitPrice:    1500,
			Subtotal:     3000,
		}},
		TotalAmount: 3000,
		Status:      StatusPending,
	}
}

func TestBookingConfirm(t *testing.T) {
	tests := []struct {
		name    string
		status  Status
		wantErr error
	}{
		{name: "pending booking can be confirmed", status: StatusPending},
		{name: "cancelled booking cannot be confirmed", status: StatusCancelled, wantErr: ErrBookingCannotBeConfirmed},
		{name: "confirmed booking cannot be confirmed again", status: StatusConfirmed, wantErr: ErrBookingCannotBeConfirmed},
		{name: "expired booking cannot be confirmed", status: StatusExpired, wantErr: ErrBookingCannotBeConfirmed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := validBooking()
			b.Status = tt.status

			err := b.Confirm()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && b.Status != StatusConfirmed {
				t.Fatalf("expected confirmed status, got %s", b.Status)
			}
			if tt.wantErr == nil && b.ExpiresAt != nil {
				t.Fatal("confirmed booking should clear expiration")
			}
		})
	}
}

func TestBookingCancel(t *testing.T) {
	pending := validBooking()
	if err := pending.Cancel(); err != nil {
		t.Fatal(err)
	}
	if pending.Status != StatusCancelled {
		t.Fatalf("expected cancelled, got %s", pending.Status)
	}

	confirmed := validBooking()
	confirmed.Status = StatusConfirmed
	if err := confirmed.Cancel(); !errors.Is(err, ErrBookingCannotBeCancelled) {
		t.Fatalf("expected cancel error, got %v", err)
	}
	if confirmed.Status != StatusConfirmed {
		t.Fatal("failed cancel must not change status")
	}
}

func TestBookingExpire(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Minute)
	future := now.Add(time.Minute)

	pending := validBooking()
	pending.ExpiresAt = &past
	if err := pending.Expire(now); err != nil {
		t.Fatal(err)
	}
	if pending.Status != StatusExpired {
		t.Fatalf("expected expired, got %s", pending.Status)
	}

	notYet := validBooking()
	notYet.ExpiresAt = &future
	if err := notYet.Expire(now); !errors.Is(err, ErrBookingNotExpired) {
		t.Fatalf("expected not expired, got %v", err)
	}

	confirmed := validBooking()
	confirmed.Status = StatusConfirmed
	confirmed.ExpiresAt = &past
	if err := confirmed.Expire(now); !errors.Is(err, ErrBookingCannotBeExpired) {
		t.Fatalf("expected cannot expire, got %v", err)
	}
}

func TestBookingIsExpired(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Second)
	future := now.Add(time.Minute)

	expired := validBooking()
	expired.ExpiresAt = &past
	if !expired.IsExpired(now) {
		t.Fatal("pending booking past ExpiresAt should be expired")
	}

	open := validBooking()
	open.ExpiresAt = &future
	if open.IsExpired(now) {
		t.Fatal("pending booking before ExpiresAt should not be expired")
	}

	confirmed := validBooking()
	confirmed.Status = StatusConfirmed
	confirmed.ExpiresAt = &past
	if confirmed.IsExpired(now) {
		t.Fatal("confirmed booking is not an expired hold")
	}
}

func TestBookingValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Booking)
		wantErr error
	}{
		{name: "valid online booking", mutate: func(*Booking) {}},
		{name: "missing event", mutate: func(b *Booking) { b.EventID = "" }, wantErr: ErrEventIDRequired},
		{name: "missing buyer name", mutate: func(b *Booking) { b.BuyerName = " " }, wantErr: ErrBuyerNameRequired},
		{name: "missing buyer email", mutate: func(b *Booking) { b.BuyerEmail = "" }, wantErr: ErrBuyerEmailRequired},
		{name: "missing buyer phone", mutate: func(b *Booking) { b.BuyerPhone = "" }, wantErr: ErrBuyerPhoneRequired},
		{name: "unknown channel", mutate: func(b *Booking) { b.SalesChannel = "wire" }, wantErr: ErrInvalidSalesChannel},
		{name: "pos sale without operator", mutate: func(b *Booking) { b.SalesChannel = ChannelPOS }, wantErr: ErrPOSOperatorRequired},
		{name: "online sale with operator", mutate: func(b *Booking) { b.SoldByUserID = "pos-1" }, wantErr: ErrInvalidSalesChannel},
		{name: "no items", mutate: func(b *Booking) { b.Items = nil }, wantErr: ErrBookingItemsRequired},
		{name: "non positive total", mutate: func(b *Booking) { b.TotalAmount = 0 }, wantErr: ErrInvalidBookingAmount},
		{name: "unknown status", mutate: func(b *Booking) { b.Status = "hold" }, wantErr: ErrInvalidBookingStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := validBooking()
			tt.mutate(b)
			err := b.Validate()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}

	pos := validBooking()
	pos.SalesChannel = ChannelPOS
	pos.SoldByUserID = "pos-1"
	if err := pos.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestBookingItemValidateAndSubtotal(t *testing.T) {
	item := BookingItem{
		EventID:      "event-1",
		TicketTypeID: "ticket-1",
		Quantity:     3,
		UnitPrice:    2500,
		Subtotal:     7500,
	}
	if err := item.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := item.CalculateSubtotal(); got != 7500 {
		t.Fatalf("expected 7500, got %d", got)
	}

	item.Quantity = 0
	if err := item.Validate(); !errors.Is(err, ErrInvalidItemQuantity) {
		t.Fatalf("expected quantity error, got %v", err)
	}

	item.Quantity = 2
	item.UnitPrice = -1
	item.Subtotal = -2
	if err := item.Validate(); !errors.Is(err, ErrInvalidItemPrice) {
		t.Fatalf("expected price error, got %v", err)
	}

	item.UnitPrice = 1000
	item.Subtotal = 1000
	if err := item.Validate(); !errors.Is(err, ErrInvalidItemSubtotal) {
		t.Fatalf("expected subtotal error, got %v", err)
	}
}
