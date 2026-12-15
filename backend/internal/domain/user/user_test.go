package user

import (
	"errors"
	"testing"
)

func TestUserValidate(t *testing.T) {
	valid := &User{
		FullName:     "Ada Lovelace",
		Email:        "ada@example.com",
		PasswordHash: "hash",
		Role:         RoleCustomer,
	}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}

	valid.FullName = " "
	if err := valid.Validate(); !errors.Is(err, ErrInvalidFullName) {
		t.Fatalf("expected name error, got %v", err)
	}

	valid.FullName = "Ada"
	valid.Role = "guest"
	if err := valid.Validate(); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected role error, got %v", err)
	}
}

func TestUserActivation(t *testing.T) {
	u := &User{}
	u.Activate()
	if !u.IsActive {
		t.Fatal("expected active user")
	}
	u.Deactivate()
	if u.IsActive {
		t.Fatal("expected inactive user")
	}
}
