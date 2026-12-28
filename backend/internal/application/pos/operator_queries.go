package pos

import (
	"context"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
)

type SaleItemSummary struct {
	TicketTypeID string
	TicketName   string
	Quantity     int
	UnitPrice    int64
	Subtotal     int64
}

type OperatorSale struct {
	ID               string
	BookingReference string
	EventID          string
	EventTitle       string
	OperatorID       string
	BuyerName        string
	TotalAmount      int64
	Currency         string
	PaymentMethod    string
	Status           string
	Items            []SaleItemSummary
	CreatedAt        time.Time
}

type OperatorQueryRepository interface {
	ListEventsByOperator(ctx context.Context, operatorUserID string) ([]*eventdomain.Event, error)
	ListSalesByOperator(ctx context.Context, operatorUserID string) ([]OperatorSale, error)
}

type ListOperatorEventsUseCase struct {
	queries OperatorQueryRepository
}

func NewListOperatorEventsUseCase(queries OperatorQueryRepository) *ListOperatorEventsUseCase {
	return &ListOperatorEventsUseCase{queries: queries}
}

func (uc *ListOperatorEventsUseCase) Execute(ctx context.Context, operatorUserID string) ([]*eventdomain.Event, error) {
	if operatorUserID == "" {
		return nil, ErrUnauthorized
	}
	return uc.queries.ListEventsByOperator(ctx, operatorUserID)
}

type ListOperatorSalesUseCase struct {
	queries OperatorQueryRepository
}

func NewListOperatorSalesUseCase(queries OperatorQueryRepository) *ListOperatorSalesUseCase {
	return &ListOperatorSalesUseCase{queries: queries}
}

func (uc *ListOperatorSalesUseCase) Execute(ctx context.Context, operatorUserID string) ([]OperatorSale, error) {
	if operatorUserID == "" {
		return nil, ErrUnauthorized
	}
	return uc.queries.ListSalesByOperator(ctx, operatorUserID)
}
