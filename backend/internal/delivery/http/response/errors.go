package response

import "github.com/gin-gonic/gin"

// ErrorDetail describes an API error.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrorResponse is the standard structure for failed responses.
type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

// Fail sends a standard error response.
func Fail(
	c *gin.Context,
	status int,
	code string,
	message string,
) {
	c.JSON(status, ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

// ValidationFail sends validation errors.
func ValidationFail(
	c *gin.Context,
	details any,
) {
	c.JSON(400, ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    "VALIDATION_ERROR",
			Message: "The submitted data is invalid.",
			Details: details,
		},
	})
}

// Unauthorized sends an authentication error.
func Unauthorized(c *gin.Context, message string) {
	Fail(c, 401, "UNAUTHORIZED", message)
}

// Forbidden sends an authorization error.
func Forbidden(c *gin.Context, message string) {
	Fail(c, 403, "FORBIDDEN", message)
}

// NotFound sends a resource-not-found error.
func NotFound(c *gin.Context, message string) {
	Fail(c, 404, "NOT_FOUND", message)
}

// InternalServerError sends an internal server error.
func InternalServerError(c *gin.Context) {
	Fail(
		c,
		500,
		"INTERNAL_SERVER_ERROR",
		"An unexpected error occurred.",
	)
}
