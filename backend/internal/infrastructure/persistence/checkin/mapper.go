package checkin

import (
	"github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

func scanCheckIn(scanner interface {
	Scan(dest ...any) error
}) (*checkin.CheckIn, error) {
	item := &checkin.CheckIn{}

	err := scanner.Scan(
		&item.ID,
		&item.TicketID,
		&item.ScannerUserID,
		&item.CheckedInAt,
		&item.Notes,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}
