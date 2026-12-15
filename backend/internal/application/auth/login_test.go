package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"golang.org/x/crypto/bcrypt"
)

func TestLoginUseCase(t *testing.T) {
	ctx := context.Background()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-horse"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	repo := newFakeUserRepo()
	repo.add(&user.User{
		ID:           "user-1",
		FullName:     "Ada Lovelace",
		Email:        "ada@example.com",
		PasswordHash: string(hash),
		Role:         user.RoleCustomer,
		IsActive:     true,
	})

	t.Run("returns a token for the correct password", func(t *testing.T) {
		uc := NewLoginUseCase(repo, fakeTokens{token: "jwt-1"})
		out, err := uc.Execute(ctx, LoginInput{Email: "ada@example.com", Password: "correct-horse"})
		if err != nil {
			t.Fatal(err)
		}
		if out.Token != "jwt-1" || out.User.ID != "user-1" {
			t.Fatalf("unexpected login result: %+v", out)
		}
	})

	t.Run("rejects the wrong password", func(t *testing.T) {
		uc := NewLoginUseCase(repo, fakeTokens{})
		_, err := uc.Execute(ctx, LoginInput{Email: "ada@example.com", Password: "wrong"})
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("expected invalid credentials, got %v", err)
		}
	})

	t.Run("rejects a missing user", func(t *testing.T) {
		uc := NewLoginUseCase(repo, fakeTokens{})
		_, err := uc.Execute(ctx, LoginInput{Email: "missing@example.com", Password: "correct-horse"})
		if !errors.Is(err, user.ErrUserNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	})

	t.Run("rejects an inactive account", func(t *testing.T) {
		inactive := newFakeUserRepo()
		inactive.add(&user.User{
			ID:           "user-2",
			Email:        "off@example.com",
			PasswordHash: string(hash),
			Role:         user.RoleCustomer,
			IsActive:     false,
		})
		uc := NewLoginUseCase(inactive, fakeTokens{})
		_, err := uc.Execute(ctx, LoginInput{Email: "off@example.com", Password: "correct-horse"})
		if !errors.Is(err, user.ErrUserInactive) {
			t.Fatalf("expected inactive, got %v", err)
		}
	})
}
