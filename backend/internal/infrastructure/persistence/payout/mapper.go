package payout

import (
	"encoding/json"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
)

func scanPayout(scanner interface {
	Scan(dest ...any) error
}) (*payoutdomain.Payout, error) {
	item := &payoutdomain.Payout{}
	var destinationJSON []byte

	err := scanner.Scan(
		&item.ID,
		&item.PayoutReference,
		&item.OrganizerID,
		&item.BalanceID,
		&item.RequestedBy,
		&item.ReviewedBy,
		&item.Amount,
		&item.Currency,
		&item.Method,
		&destinationJSON,
		&item.Status,
		&item.AdminNote,
		&item.ExternalReference,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(destinationJSON) > 0 {
		if err := json.Unmarshal(destinationJSON, &item.DestinationDetails); err != nil {
			return nil, err
		}
	}

	return item, nil
}

func scanBalance(scanner interface {
	Scan(dest ...any) error
}) (*payoutdomain.OrganizerBalance, error) {
	item := &payoutdomain.OrganizerBalance{}

	err := scanner.Scan(
		&item.ID,
		&item.OrganizerID,
		&item.Currency,
		&item.AvailableAmount,
		&item.PendingPayoutAmount,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}

func scanBalanceTransaction(scanner interface {
	Scan(dest ...any) error
}) (*payoutdomain.BalanceTransaction, error) {
	item := &payoutdomain.BalanceTransaction{}

	err := scanner.Scan(
		&item.ID,
		&item.OrganizerID,
		&item.BalanceID,
		&item.Type,
		&item.Amount,
		&item.Currency,
		&item.SourceType,
		&item.SourceID,
		&item.Description,
		&item.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}
