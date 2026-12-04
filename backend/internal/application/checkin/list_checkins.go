package checkin

import (
	"context"

	checkindomain "github.com/Sam44556/ticket-booking/backend/internal/domain/checkin"
)

type ListCheckInsUseCase struct {
	checkIns checkindomain.Repository
}

func NewListCheckInsUseCase(
	checkIns checkindomain.Repository,
) *ListCheckInsUseCase {
	return &ListCheckInsUseCase{
		checkIns: checkIns,
	}
}

func (uc *ListCheckInsUseCase) Execute(
	ctx context.Context,
	scannerUserID string,
) ([]checkindomain.CheckIn, error) {
	if scannerUserID == "" {
		return nil, ErrUnauthorized
	}

	return uc.checkIns.GetByScannerUserID(ctx, scannerUserID)
}
