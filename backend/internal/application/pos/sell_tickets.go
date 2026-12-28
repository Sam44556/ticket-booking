package pos

import (
	"context"
	"errors"
	"strings"
	"time"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type CashReferenceGenerator interface {
	Generate() (string, error)
}

type SellTicketsUseCase struct {
	users      userdomain.Repository
	organizers organizerdomain.Repository
	events     eventdomain.Repository
	staff      posdomain.Repository

	transaction POSTransaction
	references  CashReferenceGenerator
}

func NewSellTicketsUseCase(
	users userdomain.Repository,
	organizers organizerdomain.Repository,
	events eventdomain.Repository,
	staff posdomain.Repository,
	transaction POSTransaction,
	references CashReferenceGenerator,
) *SellTicketsUseCase {
	return &SellTicketsUseCase{
		users:       users,
		organizers:  organizers,
		events:      events,
		staff:       staff,
		transaction: transaction,
		references:  references,
	}
}

type SellTicketsInput struct {
	SoldByUserID string
	EventID      string

	BuyerName     string
	BuyerEmail    string
	BuyerPhone    string
	PaymentMethod string

	Items []CashSaleItem
}

func (uc *SellTicketsUseCase) Execute(
	ctx context.Context,
	input SellTicketsInput,
) (*CashSaleResult, error) {

	// 1. Validate basic input.
	if input.SoldByUserID == "" ||
		input.EventID == "" ||
		len(input.Items) == 0 {
		return nil, ErrInvalidSale
	}

	if strings.TrimSpace(input.BuyerName) == "" {
		input.BuyerName = "Walk-in Customer"
	}
	if input.PaymentMethod == "" {
		input.PaymentMethod = "cash"
	}
	if input.PaymentMethod != "cash" && input.PaymentMethod != "card" {
		return nil, ErrInvalidSale
	}

	for _, item := range input.Items {
		if item.TicketTypeID == "" || item.Quantity <= 0 {
			return nil, ErrInvalidSale
		}
	}

	// 2. Make sure the logged-in user exists.
	_, err := uc.users.GetByID(ctx, input.SoldByUserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 3. Find the event.
	event, err := uc.events.GetByID(ctx, input.EventID)
	if err != nil {
		return nil, ErrInvalidSale
	}

	// 4. Find which organizer owns this event.
	organizer, err := uc.organizers.GetByID(ctx, event.OrganizerID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}

	// 5. Check that the user is assigned to this organizer.
	staff, err := uc.staff.GetByUserAndOrganizer(
		ctx,
		input.SoldByUserID,
		organizer.ID,
	)
	if err != nil {
		return nil, ErrStaffNotFound
	}

	// 6. Only POS operators can sell tickets.
	if !staff.CanSellTickets() {
		return nil, ErrUnauthorized
	}

	// 7. Check that ticket sales are currently allowed.
	now := time.Now()

	if !event.CanSellTickets() {
		return nil, ErrInvalidSale
	}

	// 8. Generate an internal cash payment reference.
	cashReference, err := uc.references.Generate()
	if err != nil {
		return nil, err
	}

	// 9. Perform the entire sale in one database transaction.
	result, err := uc.transaction.CompleteCashSale(
		ctx,
		CashSaleCommand{
			EventID:       event.ID,
			OrganizerID:   organizer.ID,
			SoldByUserID:  input.SoldByUserID,
			BuyerName:     input.BuyerName,
			BuyerEmail:    input.BuyerEmail,
			BuyerPhone:    input.BuyerPhone,
			PaymentMethod: input.PaymentMethod,
			Items:         input.Items,
			CashReference: cashReference,
			Now:           now,
		},
	)

	if err != nil {
		if errors.Is(err, ErrInvalidSale) {
			return nil, err
		}

		return nil, ErrCashSaleFailed
	}

	// 10. Return the completed booking and payment.
	return result, nil
}
