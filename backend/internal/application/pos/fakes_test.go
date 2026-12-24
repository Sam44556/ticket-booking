package pos

import (
	"context"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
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
	byID     map[string]*organizerdomain.Organizer
	byUserID map[string]*organizerdomain.Organizer
}

func (f *fakeOrganizers) Create(context.Context, *organizerdomain.Organizer) error { return nil }
func (f *fakeOrganizers) GetByID(_ context.Context, id string) (*organizerdomain.Organizer, error) {
	o, ok := f.byID[id]
	if !ok {
		return nil, organizerdomain.ErrOrganizerNotFound
	}
	return o, nil
}
func (f *fakeOrganizers) GetByUserID(_ context.Context, userID string) (*organizerdomain.Organizer, error) {
	o, ok := f.byUserID[userID]
	if !ok {
		return nil, organizerdomain.ErrOrganizerNotFound
	}
	return o, nil
}
func (f *fakeOrganizers) Update(context.Context, *organizerdomain.Organizer) error { return nil }

type fakeEvents struct {
	byID map[string]*eventdomain.Event
}

func (f *fakeEvents) Create(context.Context, *eventdomain.Event) error { return nil }
func (f *fakeEvents) GetByID(_ context.Context, id string) (*eventdomain.Event, error) {
	e, ok := f.byID[id]
	if !ok {
		return nil, eventdomain.ErrEventNotFound
	}
	return e, nil
}
func (f *fakeEvents) GetByOrganizerID(context.Context, string) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *fakeEvents) GetPublished(context.Context) ([]*eventdomain.Event, error) {
	return nil, nil
}
func (f *fakeEvents) GetPublishedByID(ctx context.Context, id string) (*eventdomain.Event, error) {
	return f.GetByID(ctx, id)
}
func (f *fakeEvents) Update(context.Context, *eventdomain.Event) error { return nil }
func (f *fakeEvents) Delete(context.Context, string) error             { return nil }

type fakeStaff struct {
	byUserOrg map[string]*posdomain.Staff
}

func staffKey(userID, organizerID string) string {
	return userID + "|" + organizerID
}

func (f *fakeStaff) Create(context.Context, *posdomain.Staff) error { return nil }
func (f *fakeStaff) GetByID(context.Context, string) (*posdomain.Staff, error) {
	return nil, posdomain.ErrStaffNotFound
}
func (f *fakeStaff) GetByUserAndOrganizer(_ context.Context, userID, organizerID string) (*posdomain.Staff, error) {
	s, ok := f.byUserOrg[staffKey(userID, organizerID)]
	if !ok {
		return nil, posdomain.ErrStaffNotFound
	}
	return s, nil
}
func (f *fakeStaff) GetByOrganizerID(context.Context, string) ([]*posdomain.Staff, error) {
	return nil, nil
}
func (f *fakeStaff) UpdateRole(context.Context, string, posdomain.StaffRole) error { return nil }
func (f *fakeStaff) Delete(context.Context, string) error                          { return nil }

type fakeSaleTx struct {
	commands []CashSaleCommand
	result   *CashSaleResult
	err      error
}

func (f *fakeSaleTx) CompleteCashSale(_ context.Context, command CashSaleCommand) (*CashSaleResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.commands = append(f.commands, command)
	if f.result != nil {
		return f.result, nil
	}
	return &CashSaleResult{}, nil
}

type fakeRefs struct {
	value string
	err   error
}

func (f fakeRefs) Generate() (string, error) {
	if f.err != nil {
		return "", f.err
	}
	if f.value == "" {
		return "CASH-1", nil
	}
	return f.value, nil
}
