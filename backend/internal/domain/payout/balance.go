package payout

import (
	"errors"
	"strings"
	"time"
)

type OrganizerBalance struct {
	ID                string
	OrganizerID       string
	Currency          string
	AvailableAmount   int64
	PendingPayoutAmount int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (b *OrganizerBalance) Validate() error {
	if strings.TrimSpace(b.OrganizerID) == "" {
		return errors.New("organizer ID is required")
	}

	if strings.TrimSpace(b.Currency) == "" {
		return errors.New("currency is required")
	}

	if b.AvailableAmount < 0 {
		return errors.New("available amount cannot be negative")
	}

	if b.PendingPayoutAmount < 0 {
		return errors.New("pending payout amount cannot be negative")
	}

	return nil
}

func (b *OrganizerBalance) ReservePayout(amount int64) error {
	if amount <= 0 {
		return errors.New("payout amount must be greater than zero")
	}

	if b.AvailableAmount < amount {
		return errors.New("insufficient available balance")
	}

	b.AvailableAmount -= amount
	b.PendingPayoutAmount += amount

	return nil
}

func (b *OrganizerBalance) ReleasePayout(amount int64) error {
	if amount <= 0 {
		return errors.New("payout amount must be greater than zero")
	}

	if b.PendingPayoutAmount < amount {
		return errors.New("insufficient pending payout balance")
	}

	b.PendingPayoutAmount -= amount
	b.AvailableAmount += amount

	return nil
}

func (b *OrganizerBalance) CompletePayout(amount int64) error {
	if amount <= 0 {
		return errors.New("payout amount must be greater than zero")
	}

	if b.PendingPayoutAmount < amount {
		return errors.New("insufficient pending payout balance")
	}

	b.PendingPayoutAmount -= amount

	return nil
}
