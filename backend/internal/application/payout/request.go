package payout

import (
	"context"
	"errors"
	"strings"
	"time"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	"github.com/google/uuid"
)

type PayoutReferenceGenerator interface {
	Generate() (string, error)
}

type RequestPayoutUseCase struct {
	organizers  organizerdomain.Repository
	payouts     payoutdomain.Repository
	transaction PayoutTransaction
	references  PayoutReferenceGenerator
}

func NewRequestPayoutUseCase(
	organizers organizerdomain.Repository,
	payouts payoutdomain.Repository,
	transaction PayoutTransaction,
	references PayoutReferenceGenerator,
) *RequestPayoutUseCase {
	return &RequestPayoutUseCase{
		organizers:  organizers,
		payouts:     payouts,
		transaction: transaction,
		references:  references,
	}
}

type RequestPayoutInput struct {
	OrganizerUserID    string
	Amount             int64
	Currency           string
	Method             payoutdomain.PayoutMethod
	DestinationDetails map[string]any
}

func (uc *RequestPayoutUseCase) Execute(
	ctx context.Context,
	input RequestPayoutInput,
) (*payoutdomain.Payout, error) {

	if input.Amount <= 0 ||
		strings.TrimSpace(input.Currency) == "" ||
		len(input.DestinationDetails) == 0 {
		return nil, ErrInvalidPayout
	}

	// 1. Find the organizer belonging to the logged-in user.
	organizer, err := uc.organizers.GetByUserID(ctx, input.OrganizerUserID)
	if err != nil {
		return nil, ErrOrganizerNotFound
	}

	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	// 2. Load the organizer balance for this currency.
	balance, err := uc.payouts.GetBalanceByOrganizerID(ctx, organizer.ID, input.Currency)
	if err != nil {
		if errors.Is(err, payoutdomain.ErrBalanceNotFound) {
			return nil, ErrInsufficientBalance
		}
		return nil, err
	}

	if balance.AvailableAmount < input.Amount {
		return nil, ErrInsufficientBalance
	}

	// 3. Generate a unique payout reference.
	reference, err := uc.references.Generate()
	if err != nil {
		return nil, err
	}

	// 4. Create the payout request against the loaded balance.
	now := time.Now()
	newPayout := &payoutdomain.Payout{
		ID:                 uuid.New().String(),
		PayoutReference:    reference,
		OrganizerID:        organizer.ID,
		BalanceID:          balance.ID,
		RequestedBy:        input.OrganizerUserID,
		Amount:             input.Amount,
		Currency:           input.Currency,
		Method:             input.Method,
		DestinationDetails: input.DestinationDetails,
		Status:             payoutdomain.StatusPending,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := newPayout.Validate(); err != nil {
		return nil, ErrInvalidPayout
	}

	// 5. Reserve the money and create the payout in one transaction.
	if err := uc.transaction.RequestPayout(ctx, newPayout, now); err != nil {
		return nil, err
	}

	return newPayout, nil
}
