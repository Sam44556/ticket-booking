package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"golang.org/x/crypto/bcrypt"
)

func TestRegisterUseCase(t *testing.T) {
	ctx := context.Background()

	t.Run("registers a customer and stores a password hash", func(t *testing.T) {
		repo := newFakeUserRepo()
		uc := NewRegisterUseCase(repo)

		created, err := uc.Execute(ctx, RegisterInput{
			FullName: "Ada Lovelace",
			Email:    "ada@example.com",
			Phone:    "0911000000",
			Password: "correct-horse",
		})
		if err != nil {
			t.Fatal(err)
		}
		if created.Role != user.RoleCustomer || !created.IsActive {
			t.Fatalf("expected active customer, got %+v", created)
		}
		if created.PasswordHash == "correct-horse" {
			t.Fatal("password must be hashed before it is stored")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(created.PasswordHash), []byte("correct-horse")); err != nil {
			t.Fatal(err)
		}
		if len(repo.created) != 1 {
			t.Fatalf("expected one saved user, got %d", len(repo.created))
		}
	})

	t.Run("rejects an email that is already registered", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.add(&user.User{ID: "user-1", Email: "ada@example.com", FullName: "Ada", PasswordHash: "hash", Role: user.RoleCustomer})
		uc := NewRegisterUseCase(repo)

		_, err := uc.Execute(ctx, RegisterInput{
			FullName: "Ada Two",
			Email:    "ada@example.com",
			Password: "correct-horse",
		})
		if !errors.Is(err, user.ErrUserAlreadyExists) {
			t.Fatalf("expected already exists, got %v", err)
		}
		if len(repo.created) != 0 {
			t.Fatal("duplicate registration must not create a user")
		}
	})

	t.Run("registers a pending inactive organizer when role is organizer", func(t *testing.T) {
		repo := newFakeUserRepo()
		uc := NewRegisterUseCase(repo)

		created, err := uc.Execute(ctx, RegisterInput{
			FullName: "Org Owner",
			Email:    "org@example.com",
			Phone:    "0911223344",
			Password: "correct-horse",
			Role:     string(user.RoleOrganizer),
		})
		if err != nil {
			t.Fatal(err)
		}
		if created.Role != user.RoleOrganizer || created.IsActive {
			t.Fatalf("expected inactive organizer, got %+v", created)
		}
	})

	t.Run("rejects a blank name before saving", func(t *testing.T) {
		repo := newFakeUserRepo()
		uc := NewRegisterUseCase(repo)

		_, err := uc.Execute(ctx, RegisterInput{
			FullName: " ",
			Email:    "ada@example.com",
			Password: "correct-horse",
		})
		if !errors.Is(err, user.ErrInvalidFullName) {
			t.Fatalf("expected invalid name, got %v", err)
		}
		if len(repo.created) != 0 {
			t.Fatal("invalid user must not be saved")
		}
	})
}
