package payout

import (
	"database/sql"
	"encoding/json"

	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
)

func scanPayout(scanner interface {
	Scan(dest ...any) error
}) (*payoutdomain.Payout, error) {
	item := &payoutdomain.Payout{}
	var destinationJSON []byte
	var reviewedBy sql.NullString
	var adminNote sql.NullString
	var externalReference sql.NullString

	err := scanner.Scan(
		&item.ID,
		&item.PayoutReference,
		&item.OrganizerID,
		&item.BalanceID,
		&item.RequestedBy,
		&reviewedBy,
		&item.Amount,
		&item.Currency,
		&item.Method,
		&destinationJSON,
		&item.Status,
		&adminNote,
		&externalReference,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	item.ReviewedBy = reviewedBy.String
	item.AdminNote = adminNote.String
	item.ExternalReference = externalReference.String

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
	var description sql.NullString

	err := scanner.Scan(
		&item.ID,
		&item.OrganizerID,
		&item.BalanceID,
		&item.Type,
		&item.Amount,
		&item.Currency,
		&item.SourceType,
		&item.SourceID,
		&description,
		&item.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	item.Description = description.String

	return item, nil
}
