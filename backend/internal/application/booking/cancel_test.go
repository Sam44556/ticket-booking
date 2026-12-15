package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
)

func pendingBooking(id, customer string) *bookingdomain.Booking {
	expires := time.Now().Add(10 * time.Minute)
	return &bookingdomain.Booking{
		ID:             id,
		EventID:        "event-1",
		CustomerUserID: customer,
		BuyerName:      "Ada",
		BuyerEmail:     "ada@example.com",
		BuyerPhone:     "0911000000",
		SalesChannel:   bookingdomain.ChannelOnline,
		Status:         bookingdomain.StatusPending,
		TotalAmount:    1500,
		ExpiresAt:      &expires,
		Items: []bookingdomain.BookingItem{{
			TicketTypeID: "tt-1",
			Quantity:     1,
			UnitPrice:    1500,
			Subtotal:     1500,
		}},
	}
}

func TestCancelBookingUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("cancels a pending booking and releases inventory", func(t *testing.T) {
		repo := newFakeBookingRepo()
		repo.byID["b1"] = pendingBooking("b1", "user-1")
		tx := &fakeBookingTx{}
		err := NewCancelUseCase(repo, tx).Execute(ctx, "user-1", "b1")
		if err != nil {
			t.Fatal(err)
		}
		if len(tx.canceled) != 1 || tx.canceled[0].Status != bookingdomain.StatusCancelled {
			t.Fatalf("canceled = %+v", tx.canceled)
		}
	})

	t.Run("rejects another customer's booking", func(t *testing.T) {
		repo := newFakeBookingRepo()
		repo.byID["b1"] = pendingBooking("b1", "user-1")
		tx := &fakeBookingTx{}
		err := NewCancelUseCase(repo, tx).Execute(ctx, "user-2", "b1")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("got %v", err)
		}
		if len(tx.canceled) != 0 {
			t.Fatal("unauthorized cancel must not release inventory")
		}
	})

	t.Run("rejects a confirmed booking", func(t *testing.T) {
		repo := newFakeBookingRepo()
		b := pendingBooking("b1", "user-1")
		b.Status = bookingdomain.StatusConfirmed
		repo.byID["b1"] = b
		err := NewCancelUseCase(repo, &fakeBookingTx{}).Execute(ctx, "user-1", "b1")
		if !errors.Is(err, bookingdomain.ErrBookingCannotBeCancelled) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("returns not found", func(t *testing.T) {
		err := NewCancelUseCase(newFakeBookingRepo(), &fakeBookingTx{}).Execute(ctx, "user-1", "missing")
		if !errors.Is(err, ErrBookingNotFound) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestGetBookingUseCase(t *testing.T) {
	ctx := context.Background()
	repo := newFakeBookingRepo()
	repo.byID["b1"] = pendingBooking("b1", "user-1")
	uc := NewGetUseCase(repo)

	got, err := uc.Execute(ctx, "user-1", "b1")
	if err != nil || got.ID != "b1" {
		t.Fatalf("got %+v err %v", got, err)
	}

	_, err = uc.Execute(ctx, "user-2", "b1")
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("got %v", err)
	}
}

func TestExpireBookingUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("expires a booking past its deadline", func(t *testing.T) {
		repo := newFakeBookingRepo()
		b := pendingBooking("b1", "user-1")
		past := time.Now().Add(-time.Minute)
		b.ExpiresAt = &past
		repo.byID["b1"] = b
		tx := &fakeBookingTx{}
		if err := NewExpireUseCase(repo, tx).Execute(ctx, "b1"); err != nil {
			t.Fatal(err)
		}
		if len(tx.expired) != 1 || tx.expired[0].Status != bookingdomain.StatusExpired {
			t.Fatalf("expired = %+v", tx.expired)
		}
	})

	t.Run("leaves a booking that is still inside the window", func(t *testing.T) {
		repo := newFakeBookingRepo()
		repo.byID["b1"] = pendingBooking("b1", "user-1")
		tx := &fakeBookingTx{}
		if err := NewExpireUseCase(repo, tx).Execute(ctx, "b1"); err != nil {
			t.Fatal(err)
		}
		if len(tx.expired) != 0 {
			t.Fatal("unexpired booking must not release inventory")
		}
	})
}
