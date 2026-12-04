package checkin

import (
	"context"
	"time"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

type CheckInTransaction interface {
	CheckInTicket(
		ctx context.Context,
		ticketID string,
		scannerUserID string,
		notes string,
		now time.Time,
	) (*checkindomain.CheckIn, error)
}
