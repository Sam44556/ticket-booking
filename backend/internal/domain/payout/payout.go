package payout

import (
	"errors"
	"strings"
	"time"
)

type PayoutStatus string

const (
	StatusPending  PayoutStatus = "pending"
	StatusApproved PayoutStatus = "approved"
	StatusRejected PayoutStatus = "rejected"
	StatusPaid     PayoutStatus = "paid"
	StatusFailed   PayoutStatus = "failed"
)

type PayoutMethod string

const (
	MethodBankTransfer PayoutMethod = "bank_transfer"
	MethodMobileMoney  PayoutMethod = "mobile_money"
	MethodOther        PayoutMethod = "other"
)

type Payout struct {
	ID                string
	PayoutReference   string
	OrganizerID       string
	BalanceID         string
	RequestedBy       string
	ReviewedBy        string
	Amount            int64
	Currency          string
	Method            PayoutMethod
	DestinationDetails map[string]any
	Status            PayoutStatus
	AdminNote         string
	ExternalReference string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (p *Payout) Validate() error {
	if strings.TrimSpace(p.OrganizerID) == "" {
		return errors.New("organizer ID is required")
	}

	if strings.TrimSpace(p.BalanceID) == "" {
		return errors.New("balance ID is required")
	}

	if strings.TrimSpace(p.RequestedBy) == "" {
		return errors.New("requesting user ID is required")
	}

	if p.Amount <= 0 {
		return errors.New("payout amount must be greater than zero")
	}

	if strings.TrimSpace(p.Currency) == "" {
		return errors.New("currency is required")
	}

	if p.Method != MethodBankTransfer &&
		p.Method != MethodMobileMoney &&
		p.Method != MethodOther {
		return errors.New("invalid payout method")
	}

	return nil
}

func (p *Payout) Approve(adminID string, now time.Time) error {
	if p.Status != StatusPending {
		return errors.New("only pending payouts can be approved")
	}

	if strings.TrimSpace(adminID) == "" {
		return errors.New("admin ID is required")
	}

	p.Status = StatusApproved
	p.ReviewedBy = adminID
	p.UpdatedAt = now

	return nil
}

func (p *Payout) Reject(adminID, note string, now time.Time) error {
	if p.Status != StatusPending {
		return errors.New("only pending payouts can be rejected")
	}

	if strings.TrimSpace(adminID) == "" {
		return errors.New("admin ID is required")
	}

	p.Status = StatusRejected
	p.ReviewedBy = adminID
	p.AdminNote = note
	p.UpdatedAt = now

	return nil
}

func (p *Payout) MarkPaid(externalReference string, now time.Time) error {
	if p.Status != StatusApproved {
		return errors.New("only approved payouts can be marked as paid")
	}

	if strings.TrimSpace(externalReference) == "" {
		return errors.New("external payment reference is required")
	}

	p.Status = StatusPaid
	p.ExternalReference = externalReference
	p.UpdatedAt = now

	return nil
}

func (p *Payout) MarkFailed(note string, now time.Time) error {
	if p.Status != StatusApproved {
		return errors.New("only approved payouts can be marked as failed")
	}

	p.Status = StatusFailed
	p.AdminNote = note
	p.UpdatedAt = now

	return nil
}
