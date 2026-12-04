package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type ListPaymentsInput struct {
	BookingID string
	Limit     int
	Offset    int
}

type PaymentListItem struct {
	ID             string
	BookingID      string
	Amount         int64
	Method         payment.Method
	Status         payment.Status
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ListPaymentsOutput struct {
	Payments []PaymentListItem
	Total    int
}

type ListPaymentsUseCase struct {
	paymentRepo payment.Repository
}

func NewListPaymentsUseCase(paymentRepo payment.Repository) *ListPaymentsUseCase {
	return &ListPaymentsUseCase{
		paymentRepo: paymentRepo,
	}
}

func (uc *ListPaymentsUseCase) Execute(ctx context.Context, input ListPaymentsInput) (*ListPaymentsOutput, error) {
	// Set default pagination
	if input.Limit <= 0 {
		input.Limit = 20
	}
	if input.Offset < 0 {
		input.Offset = 0
	}

	// Get all payments for the booking
	allPayments, err := uc.paymentRepo.GetByBookingID(ctx, input.BookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}

	// Apply pagination
	total := len(allPayments)
	start := input.Offset
	if start > total {
		start = total
	}
	end := start + input.Limit
	if end > total {
		end = total
	}

	payments := allPayments[start:end]

	// Convert to output
	items := make([]PaymentListItem, len(payments))
	for i, pmt := range payments {
		items[i] = PaymentListItem{
			ID:             pmt.ID,
			BookingID:      pmt.BookingID,
			Amount:         pmt.Amount,
			Method:         pmt.Method,
			Status:         pmt.Status,
			IdempotencyKey: pmt.IdempotencyKey,
			CreatedAt:      pmt.CreatedAt,
			UpdatedAt:      pmt.UpdatedAt,
		}
	}

	return &ListPaymentsOutput{
		Payments: items,
		Total:    total,
	}, nil
}
