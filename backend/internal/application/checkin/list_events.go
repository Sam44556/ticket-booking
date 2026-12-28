package checkin

import (
	"context"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
)

type ScannerQueryRepository interface {
	ListEventsByScanner(ctx context.Context, scannerUserID string) ([]*eventdomain.Event, error)
}

type ListScannerEventsUseCase struct {
	queries ScannerQueryRepository
}

func NewListScannerEventsUseCase(queries ScannerQueryRepository) *ListScannerEventsUseCase {
	return &ListScannerEventsUseCase{queries: queries}
}

func (uc *ListScannerEventsUseCase) Execute(
	ctx context.Context,
	scannerUserID string,
) ([]*eventdomain.Event, error) {
	if scannerUserID == "" {
		return nil, ErrUnauthorized
	}
	return uc.queries.ListEventsByScanner(ctx, scannerUserID)
}
