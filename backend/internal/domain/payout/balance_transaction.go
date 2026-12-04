package payout

import (
	"errors"
	"strings"
	"time"
)

type TransactionType string

const (
	TransactionTicketSaleCredit TransactionType = "ticket_sale_credit"
	TransactionRefundDebit      TransactionType = "refund_debit"
	TransactionPayoutReserved   TransactionType = "payout_reserved"
	TransactionPayoutReleased   TransactionType = "payout_released"
	TransactionPayoutPaid       TransactionType = "payout_paid"
	TransactionAdjustmentCredit TransactionType = "adjustment_credit"
	TransactionAdjustmentDebit  TransactionType = "adjustment_debit"
)

type BalanceTransaction struct {
	ID              string
	OrganizerID     string
	BalanceID       string
	Type            TransactionType
	Amount          int64
	Currency        string
	SourceType      string
	SourceID        string
	Description     string
	CreatedAt       time.Time
}

func (t *BalanceTransaction) Validate() error {
	if strings.TrimSpace(t.OrganizerID) == "" {
		return errors.New("organizer ID is required")
	}

	if strings.TrimSpace(t.BalanceID) == "" {
		return errors.New("balance ID is required")
	}

	if t.Amount <= 0 {
		return errors.New("transaction amount must be greater than zero")
	}

	if strings.TrimSpace(t.Currency) == "" {
		return errors.New("currency is required")
	}

	if strings.TrimSpace(t.SourceType) == "" {
		return errors.New("source type is required")
	}

	if strings.TrimSpace(t.SourceID) == "" {
		return errors.New("source ID is required")
	}

	switch t.Type {
	case TransactionTicketSaleCredit,
		TransactionRefundDebit,
		TransactionPayoutReserved,
		TransactionPayoutReleased,
		TransactionPayoutPaid,
		TransactionAdjustmentCredit,
		TransactionAdjustmentDebit:
		return nil
	default:
		return errors.New("invalid balance transaction type")
	}
}
