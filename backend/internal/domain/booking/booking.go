package booking

import (
	"strings"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
	StatusExpired   Status = "expired"
)

type SalesChannel string

const (
	ChannelOnline SalesChannel = "online"
	ChannelPOS    SalesChannel = "pos"
)

type Booking struct {
	ID               string
	BookingReference string
	EventID          string
	CustomerUserID   string

	BuyerName  string
	BuyerEmail string
	BuyerPhone string

	SalesChannel SalesChannel
	SoldByUserID string

	Items       []BookingItem
	TotalAmount int64 // Amount in cents

	Status         Status
	IdempotencyKey string
	ExpiresAt      *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (b *Booking) Validate() error {
	if b.EventID == "" {
		return ErrEventIDRequired
	}

	if strings.TrimSpace(b.BuyerName) == "" {
		return ErrBuyerNameRequired
	}

	if strings.TrimSpace(b.BuyerEmail) == "" {
		return ErrBuyerEmailRequired
	}

	if strings.TrimSpace(b.BuyerPhone) == "" {
		return ErrBuyerPhoneRequired
	}

	if b.SalesChannel != ChannelOnline && b.SalesChannel != ChannelPOS {
		return ErrInvalidSalesChannel
	}

	if b.SalesChannel == ChannelPOS && b.SoldByUserID == "" {
		return ErrPOSOperatorRequired
	}

	if b.SalesChannel == ChannelOnline && b.SoldByUserID != "" {
		return ErrInvalidSalesChannel
	}

	if len(b.Items) == 0 {
		return ErrBookingItemsRequired
	}

	if b.TotalAmount <= 0 {
		return ErrInvalidBookingAmount
	}

	if b.Status != StatusPending &&
		b.Status != StatusConfirmed &&
		b.Status != StatusCancelled &&
		b.Status != StatusExpired {
		return ErrInvalidBookingStatus
	}

	return nil
}

func (b *Booking) Confirm() error {
	if b.Status != StatusPending {
		return ErrBookingCannotBeConfirmed
	}

	b.Status = StatusConfirmed
	b.ExpiresAt = nil

	return nil
}

func (b *Booking) Cancel() error {
	if b.Status != StatusPending {
		return ErrBookingCannotBeCancelled
	}

	b.Status = StatusCancelled
	b.ExpiresAt = nil

	return nil
}

func (b *Booking) Expire(now time.Time) error {
	if b.Status != StatusPending {
		return ErrBookingCannotBeExpired
	}

	if b.ExpiresAt == nil || now.Before(*b.ExpiresAt) {
		return ErrBookingNotExpired
	}

	b.Status = StatusExpired

	return nil
}

func (b *Booking) IsExpired(now time.Time) bool {
	return b.Status == StatusPending &&
		b.ExpiresAt != nil &&
		!now.Before(*b.ExpiresAt)
}

func (b *Booking) IsPending() bool {
	return b.Status == StatusPending
}

func (b *Booking) IsConfirmed() bool {
	return b.Status == StatusConfirmed
}

func (b *Booking) IsCancelled() bool {
	return b.Status == StatusCancelled
}
