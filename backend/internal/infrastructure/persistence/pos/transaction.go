package pos

import (
	"context"
	"errors"
	"fmt"

	posapp "github.com/Sam44556/ticket-booking/backend/internal/application/pos"
	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type POSTransactionManager struct {
	db *pgxpool.Pool
}

func NewPOSTransactionManager(db *pgxpool.Pool) *POSTransactionManager {
	return &POSTransactionManager{db: db}
}

var _ posapp.POSTransaction = (*POSTransactionManager)(nil)

// CompleteCashSale executes all operations needed to complete a cash sale:
// 1. Verify POS operator is authorized for this organizer
// 2. Reserve ticket inventory
// 3. Create booking with sales_channel = 'pos'
// 4. Create booking items
// 5. Create cash payment with status = 'succeeded'
// 6. Convert reserved tickets to sold tickets
// 7. Issue individual QR tickets
// 8. Credit organizer balance
// 9. Create balance ledger record
func (m *POSTransactionManager) CompleteCashSale(
	ctx context.Context,
	command posapp.CashSaleCommand,
) (*posapp.CashSaleResult, error) {
	tx, err := m.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Step 1: Verify POS operator is authorized for this organizer
	var staffExists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM organizer_staff
			WHERE user_id = $1
			  AND organizer_id = $2
			  AND staff_role = 'pos_operator'
		)
	`, command.SoldByUserID, command.OrganizerID).Scan(&staffExists)

	if err != nil {
		return nil, fmt.Errorf("failed to verify POS operator: %w", err)
	}

	if !staffExists {
		return nil, errors.New("user is not authorized as POS operator for this organizer")
	}

	// Step 2: Calculate total amount and validate items
	var totalAmount int64
	type itemDetail struct {
		TicketTypeID string
		TicketName   string
		Quantity     int
		UnitPrice    int64
		Subtotal     int64
	}
	itemDetails := make([]itemDetail, 0, len(command.Items))

	for _, item := range command.Items {
		if item.Quantity <= 0 {
			return nil, errors.New("item quantity must be greater than zero")
		}

		// Get ticket type name, price, and verify availability
		var ticketName string
		var unitPrice int64
		err = tx.QueryRow(ctx, `
			SELECT name, price::bigint
			FROM ticket_types
			WHERE id = $1
			  AND event_id = $2
			  AND is_active = TRUE
		`, item.TicketTypeID, command.EventID).Scan(&ticketName, &unitPrice)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("ticket type %s not found or not active", item.TicketTypeID)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to get ticket price: %w", err)
		}

		subtotal := unitPrice * int64(item.Quantity)
		totalAmount += subtotal

		itemDetails = append(itemDetails, itemDetail{
			TicketTypeID: item.TicketTypeID,
			TicketName:   ticketName,
			Quantity:     item.Quantity,
			UnitPrice:    unitPrice,
			Subtotal:     subtotal,
		})
	}

	// Step 3: Reserve ticket inventory
	for _, item := range itemDetails {
		result, err := tx.Exec(ctx, `
			UPDATE ticket_types
			SET quantity_reserved = quantity_reserved + $2,
				updated_at = $3
			WHERE id = $1
			  AND is_active = TRUE
			  AND quantity_total - quantity_sold - quantity_reserved >= $2
			  AND (sales_start_at IS NULL OR sales_start_at <= $3)
			  AND (sales_end_at IS NULL OR sales_end_at >= $3)
		`, item.TicketTypeID, item.Quantity, command.Now)

		if err != nil {
			return nil, fmt.Errorf("failed to reserve tickets: %w", err)
		}

		if result.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient inventory for ticket type %s", item.TicketTypeID)
		}
	}

	// Step 4: Create booking
	bookingID := uuid.NewString()
	bookingReference := generateBookingReference()

	_, err = tx.Exec(ctx, `
		INSERT INTO bookings (
			id,
			booking_reference,
			event_id,
			customer_user_id,
			buyer_name,
			buyer_email,
			buyer_phone,
			sales_channel,
			sold_by_user_id,
			total_amount,
			currency,
			status,
			idempotency_key,
			expires_at,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13, $14, $15, $16
		)
	`,
		bookingID,
		bookingReference,
		command.EventID,
		nil, // customer_user_id (walk-in customer has no account)
		command.BuyerName,
		sqlNullString(command.BuyerEmail),
		sqlNullString(command.BuyerPhone),
		"pos",
		command.SoldByUserID,
		totalAmount,
		"ETB", // currency
		"confirmed", // POS sales are immediately confirmed
		nil,         // no idempotency_key needed (cash reference is unique)
		nil,         // no expiration for confirmed bookings
		command.Now,
		command.Now,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	// Step 5: Create booking items
	bookingItemIDs := make([]string, 0, len(itemDetails))

	for _, item := range itemDetails {
		itemID := uuid.NewString()
		bookingItemIDs = append(bookingItemIDs, itemID)

		_, err = tx.Exec(ctx, `
			INSERT INTO booking_items (
				id,
				booking_id,
				event_id,
				ticket_type_id,
				quantity,
				unit_price,
				subtotal
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`,
			itemID,
			bookingID,
			command.EventID,
			item.TicketTypeID,
			item.Quantity,
			item.UnitPrice,
			item.Subtotal,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to create booking item: %w", err)
		}
	}

	// Step 6: Create payment (already succeeded)
	paymentID := uuid.NewString()
	dbPaymentMethod := "cash"
	if command.PaymentMethod == "card" {
		dbPaymentMethod = "online"
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO payments (
			id,
			booking_id,
			payment_method,
			status,
			amount,
			currency,
			provider_reference,
			idempotency_key,
			processed_by_user_id,
			processed_at,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`,
		paymentID,
		bookingID,
		dbPaymentMethod,
		"succeeded",
		totalAmount,
		"ETB",
		command.CashReference,
		nil, // no idempotency_key
		command.SoldByUserID,
		command.Now,
		command.Now,
		command.Now,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Step 7: Convert reserved tickets to sold tickets
	for _, item := range itemDetails {
		_, err = tx.Exec(ctx, `
			UPDATE ticket_types
			SET quantity_reserved = quantity_reserved - $2,
				quantity_sold = quantity_sold + $2,
				updated_at = $3
			WHERE id = $1
		`, item.TicketTypeID, item.Quantity, command.Now)

		if err != nil {
			return nil, fmt.Errorf("failed to sell tickets: %w", err)
		}
	}

	// Step 8: Issue individual QR tickets
	ticketCodes := make([]string, 0)
	issuedTickets := make([]posapp.IssuedTicket, 0)
	for i, item := range itemDetails {
		bookingItemID := bookingItemIDs[i]

		for j := 0; j < item.Quantity; j++ {
			ticketID := uuid.NewString()
			ticketCode := generateTicketCode()
			qrToken := uuid.NewString()
			ticketCodes = append(ticketCodes, ticketCode)
			issuedTickets = append(issuedTickets, posapp.IssuedTicket{
				ID:         ticketID,
				TicketCode: ticketCode,
				QRCode:     qrToken,
				TicketName: item.TicketName,
			})

			_, err = tx.Exec(ctx, `
				INSERT INTO tickets (
					id,
					ticket_code,
					booking_id,
					booking_item_id,
					event_id,
					ticket_type_id,
					qr_token,
					status,
					issued_at,
					created_at
				)
				VALUES (
					$1,
					$2,
					$3,
					$4,
					$5,
					$6,
					$7,
					'valid',
					$8,
					$8
				)
			`,
				ticketID,
				ticketCode,
				bookingID,
				bookingItemID,
				command.EventID,
				item.TicketTypeID,
				qrToken,
				command.Now,
			)

			if err != nil {
				return nil, fmt.Errorf("failed to issue ticket: %w", err)
			}
		}
	}

	// Step 9: Credit organizer balance
	// Get or create balance
	var balanceID string
	err = tx.QueryRow(ctx, `
		INSERT INTO organizer_balances (organizer_id, currency, available_amount)
		VALUES ($1, 'ETB', 0)
		ON CONFLICT (organizer_id, currency)
		DO UPDATE SET updated_at = NOW()
		RETURNING id
	`, command.OrganizerID).Scan(&balanceID)

	if err != nil {
		return nil, fmt.Errorf("failed to get/create balance: %w", err)
	}

	// Update available amount
	_, err = tx.Exec(ctx, `
		UPDATE organizer_balances
		SET available_amount = available_amount + $1,
			updated_at = $2
		WHERE id = $3
	`, totalAmount, command.Now, balanceID)

	if err != nil {
		return nil, fmt.Errorf("failed to credit balance: %w", err)
	}

	// Step 10: Record balance transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO balance_transactions (
			organizer_id,
			balance_id,
			transaction_type,
			amount,
			currency,
			source_type,
			source_id,
			description,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`,
		command.OrganizerID,
		balanceID,
		payoutdomain.TransactionTicketSaleCredit,
		totalAmount,
		"ETB",
		"payment",
		paymentID,
		fmt.Sprintf("Cash sale for booking %s", bookingReference),
		command.Now,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to record balance transaction: %w", err)
	}

	// Step 11: Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Step 12: Build result
	booking := &bookingdomain.Booking{
		ID:               bookingID,
		BookingReference: bookingReference,
		EventID:          command.EventID,
		CustomerUserID:   "",
		BuyerName:        command.BuyerName,
		BuyerEmail:       command.BuyerEmail,
		BuyerPhone:       command.BuyerPhone,
		SalesChannel:     bookingdomain.ChannelPOS,
		SoldByUserID:     command.SoldByUserID,
		TotalAmount:      totalAmount,
		Status:           bookingdomain.StatusConfirmed,
		IdempotencyKey:   "",
		ExpiresAt:        nil,
		CreatedAt:        command.Now,
		UpdatedAt:        command.Now,
	}

	payment := &paymentdomain.Payment{
		ID:                paymentID,
		BookingID:         bookingID,
		Method:            paymentdomain.MethodCash,
		Status:            paymentdomain.StatusSucceeded,
		Amount:            totalAmount,
		ProviderReference: command.CashReference,
		IdempotencyKey:    "",
		ProcessedByUserID: command.SoldByUserID,
		ProcessedAt:       &command.Now,
		CreatedAt:         command.Now,
		UpdatedAt:         command.Now,
	}

	return &posapp.CashSaleResult{
		Booking:       booking,
		Payment:       payment,
		Tickets:       ticketCodes,
		IssuedTickets: issuedTickets,
	}, nil
}

// Helper function to generate booking reference
func generateBookingReference() string {
	return fmt.Sprintf("BKG-%s", uuid.New().String()[:8])
}

// Helper function to generate ticket code
func generateTicketCode() string {
	return fmt.Sprintf("TKT-%s", uuid.New().String()[:8])
}

// Helper function to convert empty strings to NULL for database
func sqlNullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
