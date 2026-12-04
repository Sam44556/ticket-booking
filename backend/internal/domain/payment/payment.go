package payment

import (
	"strings"
	"time"
)

type Method string

const (
	MethodOnline Method = "online"
	MethodCash   Method = "cash"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusRefunded  Status = "refunded"
)

type Payment struct {
	ID        string
	BookingID string

	Method Method
	Status Status

	Amount int64 // Amount in cents

	ProviderReference string
	IdempotencyKey    string

	ProcessedByUserID string
	ProcessedAt       *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p *Payment) Validate() error {
	if p.BookingID == "" {
		return ErrBookingIDRequired
	}

	if p.Method != MethodOnline && p.Method != MethodCash {
		return ErrInvalidPaymentMethod
	}

	if p.Status != StatusPending &&
		p.Status != StatusSucceeded &&
		p.Status != StatusFailed &&
		p.Status != StatusRefunded {
		return ErrInvalidPaymentStatus
	}

	if p.Amount <= 0 {
		return ErrInvalidPaymentAmount
	}

	if p.Method == MethodCash && p.ProcessedByUserID == "" {
		return ErrPOSOperatorRequired
	}

	if p.Method == MethodOnline && p.ProcessedByUserID != "" {
		return ErrInvalidPaymentMethod
	}

	return nil
}

func (p *Payment) Succeed(providerReference string, now time.Time) error {
	if p.Status != StatusPending {
		return ErrPaymentCannotBeSucceeded
	}

	if strings.TrimSpace(providerReference) == "" {
		return ErrProviderReferenceRequired
	}

	p.Status = StatusSucceeded
	p.ProviderReference = providerReference
	p.ProcessedAt = &now

	return nil
}

func (p *Payment) Fail(now time.Time) error {
	if p.Status != StatusPending {
		return ErrPaymentCannotBeFailed
	}

	p.Status = StatusFailed
	p.ProcessedAt = &now

	return nil
}

func (p *Payment) Refund(now time.Time) error {
	if p.Status != StatusSucceeded {
		return ErrPaymentCannotBeRefunded
	}

	p.Status = StatusRefunded
	p.ProcessedAt = &now

	return nil
}

func (p *Payment) IsSuccessful() bool {
	return p.Status == StatusSucceeded
}

func (p *Payment) IsPending() bool {
	return p.Status == StatusPending
}

func (p *Payment) IsFailed() bool {
	return p.Status == StatusFailed
}

func (p *Payment) IsRefunded() bool {
	return p.Status == StatusRefunded
}
