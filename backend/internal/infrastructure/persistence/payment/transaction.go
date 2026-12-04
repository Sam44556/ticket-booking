package payment

import (
	"context"
	"fmt"
	"time"

	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
	paymentapp "github.com/Sam44556/ticket-booking/backend/internal/application/payment"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentTransactionManager struct {
	db *pgxpool.Pool
}

func NewPaymentTransactionManager(db *pgxpool.Pool) *PaymentTransactionManager {
	return &PaymentTransactionManager{
		db: db,
	}
}

// Compile-time interface check
var _ paymentapp.PaymentTransaction = (*PaymentTransactionManager)(nil)

// CompleteSuccessfulPayment executes all operations needed to complete a successful payment:
// 1. Mark payment as succeeded
// 2. Confirm booking
// 3. Sell tickets (reduce available quantity)
// 4. Issue QR tickets for each booking item
// 5. Credit organizer balance
func (m *PaymentTransactionManager) CompleteSuccessfulPayment(
	ctx context.Context,
	paymentID string,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Lock and get payment
	var payment struct {
		ID          string
		BookingID   string
		Status      string
		Amount      int64
		Method      string
		OrganizerID string
	}

	err = tx.QueryRow(ctx, `
		SELECT p.id, p.booking_id, p.status, p.amount, p.payment_method,
		       e.organizer_id
		FROM payments p
		INNER JOIN bookings b ON b.id = p.booking_id
		INNER JOIN events e ON e.id = b.event_id
		WHERE p.id = $1
		FOR UPDATE OF p
	`, paymentID).Scan(
		&payment.ID,
		&payment.BookingID,
		&payment.Status,
		&payment.Amount,
		&payment.Method,
		&payment.OrganizerID,
	)
	if err != nil {
		return fmt.Errorf("failed to lock payment: %w", err)
	}

	// Verify payment is pending
	if payment.Status != string(paymentdomain.StatusPending) {
		return fmt.Errorf("payment is not pending")
	}

	// 2. Update payment status to succeeded
	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE payments
		SET status = 'succeeded',
		    processed_at = $1,
		    updated_at = $1
		WHERE id = $2
	`, now, paymentID)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// 3. Confirm booking
	_, err = tx.Exec(ctx, `
		UPDATE bookings
		SET status = 'confirmed',
		    expires_at = NULL,
		    updated_at = $1
		WHERE id = $2
	`, now, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to confirm booking: %w", err)
	}

	// 4. Get booking items
	rows, err := tx.Query(ctx, `
		SELECT id, ticket_type_id, quantity
		FROM booking_items
		WHERE booking_id = $1
	`, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking items: %w", err)
	}
	defer rows.Close()

	type bookingItem struct {
		ID           string
		TicketTypeID string
		Quantity     int
	}

	items := make([]bookingItem, 0)
	for rows.Next() {
		var item bookingItem
		if err := rows.Scan(&item.ID, &item.TicketTypeID, &item.Quantity); err != nil {
			return fmt.Errorf("failed to scan booking item: %w", err)
		}
		items = append(items, item)
	}
	rows.Close()

	// 5. Sell tickets (reduce quantity_reserved, increase quantity_sold)
	for _, item := range items {
		_, err = tx.Exec(ctx, `
			UPDATE ticket_types
			SET quantity_reserved = quantity_reserved - $1,
			    quantity_sold = quantity_sold + $1,
			    updated_at = $2
			WHERE id = $3
		`, item.Quantity, now, item.TicketTypeID)
		if err != nil {
			return fmt.Errorf("failed to sell tickets: %w", err)
		}
	}

	// 6. Issue individual QR tickets
	for _, item := range items {
		for i := 0; i < item.Quantity; i++ {
			ticketCode := generateTicketCode()
			_, err = tx.Exec(ctx, `
				INSERT INTO tickets (
					id,
					ticket_code,
					booking_id,
					booking_item_id,
					event_id,
					ticket_type_id,
					status,
					issued_at
				)
				SELECT
					gen_random_uuid(),
					$1,
					$2,
					$3,
					bi.event_id,
					$4,
					'valid',
					$5
				FROM booking_items bi
				WHERE bi.id = $3
			`, ticketCode, payment.BookingID, item.ID, item.TicketTypeID, now)
			if err != nil {
				return fmt.Errorf("failed to issue ticket: %w", err)
			}
		}
	}

	// 7. Credit organizer balance
	// Get or create balance
	var balanceID string
	err = tx.QueryRow(ctx, `
		INSERT INTO organizer_balances (organizer_id, currency, available_amount)
		VALUES ($1, 'ETB', 0)
		ON CONFLICT (organizer_id, currency)
		DO UPDATE SET updated_at = NOW()
		RETURNING id
	`, payment.OrganizerID).Scan(&balanceID)
	if err != nil {
		return fmt.Errorf("failed to get/create balance: %w", err)
	}

	// Update available amount
	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET available_amount = available_amount + $1,
		    updated_at = $2
		WHERE id = $3
	`, float64(payment.Amount)/100.0, now, balanceID)
	if err != nil {
		return fmt.Errorf("failed to credit balance: %w", err)
	}

	// 8. Record balance transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			organizer_id,
			balance_id,
			transaction_type,
			amount,
			currency,
			source_type,
			source_id,
			description
		)
		VALUES ($1, $2, 'ticket_sale_credit', $3, 'ETB', 'payment', $4, $5)
	`, payment.OrganizerID, balanceID, float64(payment.Amount)/100.0, paymentID,
		fmt.Sprintf("Payment for booking %s", payment.BookingID))
	if err != nil {
		return fmt.Errorf("failed to record balance transaction: %w", err)
	}

	return tx.Commit(ctx)
}

// CompleteRefund executes all operations needed to complete a refund:
// 1. Mark payment as refunded
// 2. Cancel booking
// 3. Restore tickets (increase available quantity)
// 4. Cancel issued tickets
// 5. Debit organizer balance
func (m *PaymentTransactionManager) CompleteRefund(
	ctx context.Context,
	paymentID string,
) error {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Lock and get payment
	var payment struct {
		ID          string
		BookingID   string
		Status      string
		Amount      int64
		OrganizerID string
	}

	err = tx.QueryRow(ctx, `
		SELECT p.id, p.booking_id, p.status, p.amount, e.organizer_id
		FROM payments p
		INNER JOIN bookings b ON b.id = p.booking_id
		INNER JOIN events e ON e.id = b.event_id
		WHERE p.id = $1
		FOR UPDATE OF p
	`, paymentID).Scan(
		&payment.ID,
		&payment.BookingID,
		&payment.Status,
		&payment.Amount,
		&payment.OrganizerID,
	)
	if err != nil {
		return fmt.Errorf("failed to lock payment: %w", err)
	}

	// Verify payment is succeeded
	if payment.Status != string(paymentdomain.StatusSucceeded) {
		return fmt.Errorf("payment cannot be refunded (not succeeded)")
	}

	// 2. Update payment status to refunded
	now := time.Now()
	_, err = tx.Exec(ctx, `
		UPDATE payments
		SET status = 'refunded',
		    processed_at = $1,
		    updated_at = $1
		WHERE id = $2
	`, now, paymentID)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// 3. Cancel booking
	_, err = tx.Exec(ctx, `
		UPDATE bookings
		SET status = 'cancelled',
		    updated_at = $1
		WHERE id = $2
	`, now, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to cancel booking: %w", err)
	}

	// 4. Get booking items
	rows, err := tx.Query(ctx, `
		SELECT id, ticket_type_id, quantity
		FROM booking_items
		WHERE booking_id = $1
	`, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking items: %w", err)
	}
	defer rows.Close()

	type bookingItem struct {
		ID           string
		TicketTypeID string
		Quantity     int
	}

	items := make([]bookingItem, 0)
	for rows.Next() {
		var item bookingItem
		if err := rows.Scan(&item.ID, &item.TicketTypeID, &item.Quantity); err != nil {
			return fmt.Errorf("failed to scan booking item: %w", err)
		}
		items = append(items, item)
	}
	rows.Close()

	// 5. Restore tickets (decrease quantity_sold, increase quantity_total available)
	for _, item := range items {
		_, err = tx.Exec(ctx, `
			UPDATE ticket_types
			SET quantity_sold = quantity_sold - $1,
			    updated_at = $2
			WHERE id = $3
		`, item.Quantity, now, item.TicketTypeID)
		if err != nil {
			return fmt.Errorf("failed to restore tickets: %w", err)
		}
	}

	// 6. Cancel issued tickets
	_, err = tx.Exec(ctx, `
		UPDATE tickets
		SET status = 'refunded'
		WHERE booking_id = $1
	`, payment.BookingID)
	if err != nil {
		return fmt.Errorf("failed to cancel tickets: %w", err)
	}

	// 7. Debit organizer balance
	var balanceID string
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM organizer_balances
		WHERE organizer_id = $1 AND currency = 'ETB'
	`, payment.OrganizerID).Scan(&balanceID)
	if err != nil {
		return fmt.Errorf("failed to get balance: %w", err)
	}

	// Update available amount
	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET available_amount = available_amount - $1,
		    updated_at = $2
		WHERE id = $3
	`, float64(payment.Amount)/100.0, now, balanceID)
	if err != nil {
		return fmt.Errorf("failed to debit balance: %w", err)
	}

	// 8. Record balance transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			organizer_id,
			balance_id,
			transaction_type,
			amount,
			currency,
			source_type,
			source_id,
			description
		)
		VALUES ($1, $2, 'refund_debit', $3, 'ETB', 'payment', $4, $5)
	`, payment.OrganizerID, balanceID, float64(payment.Amount)/100.0, paymentID,
		fmt.Sprintf("Refund for booking %s", payment.BookingID))
	if err != nil {
		return fmt.Errorf("failed to record balance transaction: %w", err)
	}

	return tx.Commit(ctx)
}

// Helper function to generate ticket code
func generateTicketCode() string {
	return fmt.Sprintf("TKT-%s", uuid.New().String()[:8])
}
