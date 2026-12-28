package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
	"github.com/google/uuid"
)

type CreatePaymentInput struct {
	BookingID      string
	Method         payment.Method
	IdempotencyKey string
}

type CreatePaymentOutput struct {
	PaymentID string
	Amount    int64
	Status    payment.Status
	CreatedAt time.Time
}

type CreatePaymentUseCase struct {
	paymentRepo payment.Repository
	bookingRepo booking.Repository
}

func NewCreatePaymentUseCase(
	paymentRepo payment.Repository,
	bookingRepo booking.Repository,
) *CreatePaymentUseCase {
	return &CreatePaymentUseCase{
		paymentRepo: paymentRepo,
		bookingRepo: bookingRepo,
	}
}

func (uc *CreatePaymentUseCase) Execute(ctx context.Context, input CreatePaymentInput) (*CreatePaymentOutput, error) {
	// Check idempotency - if payment already exists with this key, return it
	if input.IdempotencyKey != "" {
		existingPayment, err := uc.paymentRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if err == nil && existingPayment != nil {
			return &CreatePaymentOutput{
				PaymentID: existingPayment.ID,
				Amount:    existingPayment.Amount,
				Status:    existingPayment.Status,
				CreatedAt: existingPayment.CreatedAt,
			}, nil
		}
		if err != nil && !errors.Is(err, payment.ErrPaymentNotFound) {
			return nil, fmt.Errorf("failed to check idempotency key: %w", err)
		}
	}

	// Get booking
	bkg, err := uc.bookingRepo.GetByID(ctx, input.BookingID)
	if err != nil {
		if errors.Is(err, booking.ErrBookingNotFound) {
			return nil, booking.ErrBookingNotFound
		}
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	// Validate booking can be paid
	if bkg.Status != booking.StatusPending {
		return nil, ErrBookingNotPayable
	}

	// Check if booking is expired
	expiresAt := bkg.CreatedAt.Add(15 * time.Minute)
	if time.Now().After(expiresAt) {
		return nil, ErrBookingExpired
	}

	// Validate payment method
	if input.Method != payment.MethodOnline && input.Method != payment.MethodCash {
		return nil, ErrInvalidPaymentMethod
	}

	// Create payment
	pmt := &payment.Payment{
		ID:             uuid.New().String(),
		BookingID:      input.BookingID,
		Amount:         bkg.TotalAmount,
		Method:         input.Method,
		Status:         payment.StatusPending,
		IdempotencyKey: input.IdempotencyKey,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Validate payment
	if err := pmt.Validate(); err != nil {
		return nil, err
	}

	// Save payment
	if err := uc.paymentRepo.Create(ctx, pmt); err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	return &CreatePaymentOutput{
		PaymentID: pmt.ID,
		Amount:    pmt.Amount,
		Status:    pmt.Status,
		CreatedAt: pmt.CreatedAt,
	}, nil
}
