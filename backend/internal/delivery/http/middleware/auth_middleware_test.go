package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	authapp "github.com/Sam44556/ticket-booking/backend/internal/application/auth"
	"github.com/gin-gonic/gin"
)

type fakeVerifier struct {
	claims *authapp.TokenClaims
	err    error
}

func (f fakeVerifier) Verify(string) (*authapp.TokenClaims, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.claims, nil
}

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	run := func(header string, verifier authapp.TokenVerifier) *httptest.ResponseRecorder {
		router := gin.New()
		router.Use(AuthMiddleware(verifier))
		router.GET("/secure", func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})
		req := httptest.NewRequest(http.MethodGet, "/secure", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	t.Run("missing token", func(t *testing.T) {
		rec := run("", fakeVerifier{})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("incorrect format", func(t *testing.T) {
		rec := run("Token abc", fakeVerifier{})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		rec := run("Bearer bad", fakeVerifier{err: errors.New("expired")})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("valid token continues", func(t *testing.T) {
		rec := run("Bearer good", fakeVerifier{claims: &authapp.TokenClaims{UserID: "user-1", Role: "customer"}})
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
	})
}

func TestRequireRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	run := func(role string, setRole bool) *httptest.ResponseRecorder {
		router := gin.New()
		router.Use(func(c *gin.Context) {
			if setRole {
				c.Set(UserRoleKey, role)
			}
			c.Next()
		})
		router.Use(RequireRoles("admin"))
		router.POST("/admin/payouts/approve", func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})
		req := httptest.NewRequest(http.MethodPost, "/admin/payouts/approve", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if rec := run("customer", true); rec.Code != http.StatusForbidden {
		t.Fatalf("customer status %d", rec.Code)
	}
	if rec := run("admin", true); rec.Code != http.StatusNoContent {
		t.Fatalf("admin status %d", rec.Code)
	}
	if rec := run("", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing role status %d", rec.Code)
	}
}
