package middleware

import (
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"

	"github.com/gin-gonic/gin"
)

func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get the role saved by AuthMiddleware.
		role, exists := GetUserRole(c)

		if !exists {
			response.Unauthorized(c, "Authentication is required.")
			c.Abort()
			return
		}

		// Check whether the user's role is allowed.
		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		// The user is logged in but doesn't have permission.
		response.Forbidden(c, "You do not have permission to perform this action.")
		c.Abort()
	}
}
