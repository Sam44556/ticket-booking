package payout

import "context"

type Repository interface {
	CreatePayout(ctx context.Context, payout *Payout) error

	GetPayoutByID(ctx context.Context, id string) (*Payout, error)

	GetPayoutByReference(
		ctx context.Context,
		reference string,
	) (*Payout, error)

	GetPayoutsByOrganizerID(
		ctx context.Context,
		organizerID string,
	) ([]Payout, error)

	GetPayoutsByStatus(
		ctx context.Context,
		status PayoutStatus,
	) ([]Payout, error)

	UpdatePayout(ctx context.Context, payout *Payout) error

	GetBalanceByOrganizerID(
		ctx context.Context,
		organizerID string,
		currency string,
	) (*OrganizerBalance, error)

	UpdateBalance(ctx context.Context, balance *OrganizerBalance) error

	CreateBalanceTransaction(
		ctx context.Context,
		transaction *BalanceTransaction,
	) error

	GetTransactionsByOrganizerID(
		ctx context.Context,
		organizerID string,
	) ([]BalanceTransaction, error)
}
