package payment

import "context"

// PaymentTransaction defines the interface for atomic payment operations
// that must be executed within a database transaction.
type PaymentTransaction interface {
	// CompleteSuccessfulPayment executes all operations needed to complete a successful payment:
	// 1. Mark payment as succeeded
	// 2. Confirm booking
	// 3. Sell tickets (reduce available quantity)
	// 4. Issue QR tickets for each booking item
	// 5. Credit organizer balance
	CompleteSuccessfulPayment(ctx context.Context, paymentID string) error

	// CompleteRefund executes all operations needed to complete a refund:
	// 1. Mark payment as refunded
	// 2. Cancel booking
	// 3. Restore tickets (increase available quantity)
	// 4. Debit organizer balance
	CompleteRefund(ctx context.Context, paymentID string) error
}
