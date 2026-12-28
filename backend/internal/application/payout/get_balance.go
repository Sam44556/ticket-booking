package payout

import (
	"context"
	"errors"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
)

const balanceCurrency = "ETB"

type OrganizerBalanceSummary struct {
	OrganizerID         string
	Currency            string
	AvailableAmount     int64
	PendingPayoutAmount int64
	TotalEarnedAmount   int64
}

type GetOrganizerBalanceUseCase struct {
	organizers organizerdomain.Repository
	payouts    payoutdomain.Repository
}

func NewGetOrganizerBalanceUseCase(
	organizers organizerdomain.Repository,
	payouts payoutdomain.Repository,
) *GetOrganizerBalanceUseCase {
	return &GetOrganizerBalanceUseCase{
		organizers: organizers,
		payouts:    payouts,
	}
}

func (uc *GetOrganizerBalanceUseCase) Execute(
	ctx context.Context,
	organizerUserID string,
) (*OrganizerBalanceSummary, error) {
	organizer, err := uc.organizers.GetByUserID(ctx, organizerUserID)
	if err != nil {
		if errors.Is(err, organizerdomain.ErrOrganizerNotFound) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}
	if !organizer.CanManageEvents() {
		return nil, ErrUnauthorized
	}

	summary := &OrganizerBalanceSummary{
		OrganizerID: organizer.ID,
		Currency:    balanceCurrency,
	}

	balance, err := uc.payouts.GetBalanceByOrganizerID(ctx, organizer.ID, balanceCurrency)
	if err != nil && !errors.Is(err, payoutdomain.ErrBalanceNotFound) {
		return nil, err
	}
	if balance != nil {
		summary.AvailableAmount = balance.AvailableAmount
		summary.PendingPayoutAmount = balance.PendingPayoutAmount
	}

	transactions, err := uc.payouts.GetTransactionsByOrganizerID(ctx, organizer.ID)
	if err != nil {
		return nil, err
	}
	for _, transaction := range transactions {
		if transaction.Currency != balanceCurrency {
			continue
		}

		switch transaction.Type {
		case payoutdomain.TransactionTicketSaleCredit, payoutdomain.TransactionAdjustmentCredit:
			summary.TotalEarnedAmount += transaction.Amount
		case payoutdomain.TransactionRefundDebit, payoutdomain.TransactionAdjustmentDebit:
			summary.TotalEarnedAmount -= transaction.Amount
		}
	}

	return summary, nil
}
