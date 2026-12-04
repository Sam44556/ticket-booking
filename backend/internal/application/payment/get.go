package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type GetPaymentInput struct {
	PaymentID string
}

type GetPaymentOutput struct {
	ID             string
	BookingID      string
	Amount         int64
	Method         payment.Method
	Status         payment.Status
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type GetPaymentUseCase struct {
	paymentRepo payment.Repository
}

func NewGetPaymentUseCase(paymentRepo payment.Repository) *GetPaymentUseCase {
	return &GetPaymentUseCase{
		paymentRepo: paymentRepo,
	}
}

func (uc *GetPaymentUseCase) Execute(ctx context.Context, input GetPaymentInput) (*GetPaymentOutput, error) {
	pmt, err := uc.paymentRepo.GetByID(ctx, input.PaymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return &GetPaymentOutput{
		ID:             pmt.ID,
		BookingID:      pmt.BookingID,
		Amount:         pmt.Amount,
		Method:         pmt.Method,
		Status:         pmt.Status,
		IdempotencyKey: pmt.IdempotencyKey,
		CreatedAt:      pmt.CreatedAt,
		UpdatedAt:      pmt.UpdatedAt,
	}, nil
}
