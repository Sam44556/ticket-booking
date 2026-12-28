package middleware

import (
	"strings"

	authapp "github.com/Sam44556/ticket-booking/backend/internal/application/auth"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(verifier authapp.TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {

		// STEP 1: Read Authorization header.
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			response.Unauthorized(c, "Authorization token is required.")
			c.Abort()
			return
		}

		// STEP 2: Split "Bearer TOKEN".
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c, "Invalid authorization header.")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// STEP 3: Verify JWT.
		claims, err := verifier.Verify(tokenString)

		if err != nil {
			response.Unauthorized(c, "Invalid or expired token.")
			c.Abort()
			return
		}

		// STEP 4: Save user information in Gin context.
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserRoleKey, claims.Role)

		// STEP 5: Continue to the next middleware or handler.
		c.Next()
	}
}

// OptionalAuthMiddleware extracts user claims when a valid Bearer token is provided,
// allowing public endpoints to tailor responses without rejecting unauthenticated callers.
func OptionalAuthMiddleware(verifier authapp.TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.Next()
			return
		}

		claims, err := verifier.Verify(parts[1])
		if err != nil {
			c.Next()
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Set(UserRoleKey, claims.Role)
		c.Next()
	}
}
