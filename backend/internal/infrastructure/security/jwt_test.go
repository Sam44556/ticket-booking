package security

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTService(t *testing.T) {
	svc := NewJWTService("test-secret", time.Hour)

	token, err := svc.Generate("user-1", "customer")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := svc.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "user-1" || claims.Role != "customer" {
		t.Fatalf("%+v", claims)
	}

	if _, err := svc.Verify("not-a-token"); err == nil {
		t.Fatal("expected invalid token")
	}

	expired := NewJWTService("test-secret", -time.Minute)
	old, err := expired.Generate("user-1", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := expired.Verify(old); err == nil {
		t.Fatal("expected expired token")
	}

	other := NewJWTService("other-secret", time.Hour)
	if _, err := other.Verify(token); err == nil {
		t.Fatal("expected signature mismatch")
	}

	parsed, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return []byte("test-secret"), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatal(err)
	}
}
