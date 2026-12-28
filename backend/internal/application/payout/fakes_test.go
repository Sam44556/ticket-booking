package payout

import (
	"context"
	"time"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type fakeUsers struct {
	byID map[string]*userdomain.User
}

func (f *fakeUsers) Create(context.Context, *userdomain.User) error { return nil }
func (f *fakeUsers) GetByID(_ context.Context, id string) (*userdomain.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, userdomain.ErrUserNotFound
	}
	return u, nil
}
func (f *fakeUsers) GetByEmail(context.Context, string) (*userdomain.User, error) {
	return nil, userdomain.ErrUserNotFound
}
func (f *fakeUsers) Update(context.Context, *userdomain.User) error { return nil }
func (f *fakeUsers) ExistsByEmail(context.Context, string) (bool, error) {
	return false, nil
}

type fakeOrganizers struct {
	byUser map[string]*organizerdomain.Organizer
}

func (f *fakeOrganizers) Create(context.Context, *organizerdomain.Organizer) error { return nil }
func (f *fakeOrganizers) GetByID(context.Context, string) (*organizerdomain.Organizer, error) {
	return nil, organizerdomain.ErrOrganizerNotFound
}
func (f *fakeOrganizers) GetByUserID(_ context.Context, userID string) (*organizerdomain.Organizer, error) {
	o, ok := f.byUser[userID]
	if !ok {
		return nil, organizerdomain.ErrOrganizerNotFound
	}
	return o, nil
}
func (f *fakeOrganizers) Update(context.Context, *organizerdomain.Organizer) error { return nil }

type fakePayouts struct {
	byID            map[string]*payoutdomain.Payout
	balances        map[string]*payoutdomain.OrganizerBalance
	balanceErr      error
	transactions    []payoutdomain.BalanceTransaction
	transactionsErr error
}

func (f *fakePayouts) CreatePayout(context.Context, *payoutdomain.Payout) error { return nil }
func (f *fakePayouts) GetPayoutByID(_ context.Context, id string) (*payoutdomain.Payout, error) {
	p, ok := f.byID[id]
	if !ok {
		return nil, payoutdomain.ErrPayoutNotFound
	}
	return p, nil
}
func (f *fakePayouts) GetPayoutByReference(context.Context, string) (*payoutdomain.Payout, error) {
	return nil, payoutdomain.ErrPayoutNotFound
}
func (f *fakePayouts) GetPayoutsByOrganizerID(context.Context, string) ([]payoutdomain.Payout, error) {
	return nil, nil
}
func (f *fakePayouts) GetPayoutsByStatus(context.Context, payoutdomain.PayoutStatus) ([]payoutdomain.Payout, error) {
	return nil, nil
}
func (f *fakePayouts) UpdatePayout(context.Context, *payoutdomain.Payout) error { return nil }
func (f *fakePayouts) GetBalanceByOrganizerID(_ context.Context, organizerID, currency string) (*payoutdomain.OrganizerBalance, error) {
	if f.balanceErr != nil {
		return nil, f.balanceErr
	}
	b, ok := f.balances[organizerID+"|"+currency]
	if !ok {
		return nil, payoutdomain.ErrBalanceNotFound
	}
	return b, nil
}
func (f *fakePayouts) UpdateBalance(context.Context, *payoutdomain.OrganizerBalance) error {
	return nil
}
func (f *fakePayouts) CreateBalanceTransaction(context.Context, *payoutdomain.BalanceTransaction) error {
	return nil
}
func (f *fakePayouts) GetTransactionsByOrganizerID(context.Context, string) ([]payoutdomain.BalanceTransaction, error) {
	return f.transactions, f.transactionsErr
}

type fakePayoutTx struct {
	requested []*payoutdomain.Payout
	approved  []string
	rejected  []string
	paid      []string
	failed    []string
	err       error
}

func (f *fakePayoutTx) RequestPayout(_ context.Context, payout *payoutdomain.Payout, _ time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.requested = append(f.requested, payout)
	return nil
}
func (f *fakePayoutTx) ApprovePayout(_ context.Context, payoutID, _ string, _ time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.approved = append(f.approved, payoutID)
	return nil
}
func (f *fakePayoutTx) RejectPayout(_ context.Context, payoutID, _, _ string, _ time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.rejected = append(f.rejected, payoutID)
	return nil
}
func (f *fakePayoutTx) MarkPayoutPaid(_ context.Context, payoutID, _ string, _ time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.paid = append(f.paid, payoutID)
	return nil
}
func (f *fakePayoutTx) MarkPayoutFailed(_ context.Context, payoutID, _ string, _ time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.failed = append(f.failed, payoutID)
	return nil
}

type fakeRefs struct{}

func (fakeRefs) Generate() (string, error) { return "PO-1", nil }
