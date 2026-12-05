package middleware

import "github.com/gin-gonic/gin"

const (
	UserIDKey   = "user_id"
	UserRoleKey = "user_role"
)

// GetUserID returns the logged-in user's ID.
func GetUserID(c *gin.Context) (string, bool) {
	value, exists := c.Get(UserIDKey)
	if !exists {
		return "", false
	}

	userID, ok := value.(string)
	return userID, ok
}

// GetUserRole returns the logged-in user's role.
func GetUserRole(c *gin.Context) (string, bool) {
	value, exists := c.Get(UserRoleKey)
	if !exists {
		return "", false
	}

	role, ok := value.(string)
	return role, ok
}
