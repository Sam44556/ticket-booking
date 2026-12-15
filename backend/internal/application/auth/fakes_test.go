package auth

import (
	"context"
	"errors"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
)

type fakeUserRepo struct {
	byID    map[string]*user.User
	byEmail map[string]*user.User
	created []*user.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byID:    map[string]*user.User{},
		byEmail: map[string]*user.User{},
	}
}

func (f *fakeUserRepo) add(u *user.User) {
	f.byID[u.ID] = u
	f.byEmail[u.Email] = u
}

func (f *fakeUserRepo) Create(_ context.Context, u *user.User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return user.ErrUserAlreadyExists
	}
	f.add(u)
	f.created = append(f.created, u)
	return nil
}

func (f *fakeUserRepo) GetByID(_ context.Context, id string) (*user.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (*user.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) Update(context.Context, *user.User) error { return nil }

func (f *fakeUserRepo) ExistsByEmail(_ context.Context, email string) (bool, error) {
	_, ok := f.byEmail[email]
	return ok, nil
}

type fakeTokens struct {
	token string
	err   error
}

func (f fakeTokens) Generate(string, string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	if f.token == "" {
		return "token-1", nil
	}
	return f.token, nil
}

var errToken = errors.New("token failed")
