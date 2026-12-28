package checkin

import (
	"database/sql"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

func scanCheckIn(scanner interface {
	Scan(dest ...any) error
}) (*checkin.CheckIn, error) {
	item := &checkin.CheckIn{}
	var notes sql.NullString

	err := scanner.Scan(
		&item.ID,
		&item.TicketID,
		&item.ScannerUserID,
		&item.CheckedInAt,
		&notes,
	)
	if err != nil {
		return nil, err
	}
	item.Notes = notes.String

	return item, nil
}
