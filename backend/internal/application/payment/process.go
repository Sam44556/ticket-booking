package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
)

type ProcessPaymentInput struct {
	PaymentID string
}

type ProcessPaymentOutput struct {
	PaymentID string
	Status    payment.Status
	UpdatedAt time.Time
}

type PaymentProcessor interface {
	Process(ctx context.Context, amount int64, method payment.Method) (bool, error)
}

type ProcessPaymentUseCase struct {
	paymentRepo  payment.Repository
	bookingRepo  booking.Repository
	txManager    PaymentTransaction
	processor    PaymentProcessor
}

func NewProcessPaymentUseCase(
	paymentRepo payment.Repository,
	bookingRepo booking.Repository,
	txManager PaymentTransaction,
	processor PaymentProcessor,
) *ProcessPaymentUseCase {
	return &ProcessPaymentUseCase{
		paymentRepo:  paymentRepo,
		bookingRepo:  bookingRepo,
		txManager:    txManager,
		processor:    processor,
	}
}

func (uc *ProcessPaymentUseCase) Execute(ctx context.Context, input ProcessPaymentInput) (*ProcessPaymentOutput, error) {
	// Get payment
	pmt, err := uc.paymentRepo.GetByID(ctx, input.PaymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Validate payment can be processed
	if pmt.Status != payment.StatusPending {
		return nil, ErrPaymentNotPending
	}

	// Get booking
	bkg, err := uc.bookingRepo.GetByID(ctx, pmt.BookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Check if booking is expired
	expiresAt := bkg.CreatedAt.Add(15 * time.Minute)
	if time.Now().After(expiresAt) {
		// Mark payment as failed
		pmt.Status = payment.StatusFailed
		pmt.UpdatedAt = time.Now()
		if err := uc.paymentRepo.Update(ctx, pmt); err != nil {
			return nil, fmt.Errorf("failed to update payment status: %w", err)
		}
		return nil, ErrBookingExpired
	}

	// Process payment with payment processor
	success, err := uc.processor.Process(ctx, pmt.Amount, pmt.Method)
	if err != nil {
		return nil, fmt.Errorf("payment processing failed: %w", err)
	}

	if !success {
		// Mark payment as failed
		pmt.Status = payment.StatusFailed
		pmt.UpdatedAt = time.Now()
		if err := uc.paymentRepo.Update(ctx, pmt); err != nil {
			return nil, fmt.Errorf("failed to update payment status: %w", err)
		}
		return &ProcessPaymentOutput{
			PaymentID: pmt.ID,
			Status:    pmt.Status,
			UpdatedAt: pmt.UpdatedAt,
		}, nil
	}

	// Execute transaction: confirm booking + sell tickets + issue QR tickets + credit organizer balance
	if err := uc.txManager.CompleteSuccessfulPayment(ctx, pmt.ID); err != nil {
		return nil, fmt.Errorf("failed to complete payment transaction: %w", err)
	}

	// Get updated payment
	pmt, err = uc.paymentRepo.GetByID(ctx, input.PaymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return &ProcessPaymentOutput{
		PaymentID: pmt.ID,
		Status:    pmt.Status,
		UpdatedAt: pmt.UpdatedAt,
	}, nil
}
