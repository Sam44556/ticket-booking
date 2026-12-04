package checkin

import (
	"context"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

type GetCheckInUseCase struct {
	checkIns checkindomain.Repository
}

func NewGetCheckInUseCase(
	checkIns checkindomain.Repository,
) *GetCheckInUseCase {
	return &GetCheckInUseCase{
		checkIns: checkIns,
	}
}

func (uc *GetCheckInUseCase) Execute(
	ctx context.Context,
	ticketID string,
	scannerUserID string,
) (*checkindomain.CheckIn, error) {
	if ticketID == "" || scannerUserID == "" {
		return nil, ErrCheckInNotFound
	}

	checkIn, err := uc.checkIns.GetByTicketID(ctx, ticketID)
	if err != nil {
		return nil, ErrCheckInNotFound
	}

	// Only the scanner who performed this check-in can view it here.
	if checkIn.ScannerUserID != scannerUserID {
		return nil, ErrUnauthorized
	}

	return checkIn, nil
}
