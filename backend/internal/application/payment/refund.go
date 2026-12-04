package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type RefundPaymentInput struct {
	PaymentID string
}

type RefundPaymentOutput struct {
	PaymentID string
	Status    payment.Status
	UpdatedAt time.Time
}

type RefundPaymentUseCase struct {
	paymentRepo payment.Repository
	txManager   PaymentTransaction
}

func NewRefundPaymentUseCase(
	paymentRepo payment.Repository,
	txManager PaymentTransaction,
) *RefundPaymentUseCase {
	return &RefundPaymentUseCase{
		paymentRepo: paymentRepo,
		txManager:   txManager,
	}
}

func (uc *RefundPaymentUseCase) Execute(ctx context.Context, input RefundPaymentInput) (*RefundPaymentOutput, error) {
	// Get payment
	pmt, err := uc.paymentRepo.GetByID(ctx, input.PaymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Validate payment can be refunded
	if pmt.Status != payment.StatusSucceeded {
		return nil, ErrPaymentNotRefundable
	}

	// Execute transaction: cancel booking + restore tickets + debit organizer balance
	if err := uc.txManager.CompleteRefund(ctx, pmt.ID); err != nil {
		return nil, fmt.Errorf("failed to complete refund transaction: %w", err)
	}

	// Get updated payment
	pmt, err = uc.paymentRepo.GetByID(ctx, input.PaymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return &RefundPaymentOutput{
		PaymentID: pmt.ID,
		Status:    pmt.Status,
		UpdatedAt: pmt.UpdatedAt,
	}, nil
}
