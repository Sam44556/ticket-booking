package response

import "github.com/gin-gonic/gin"

// SuccessResponse is the standard structure for successful responses.
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// Pagination contains pagination information.
type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// PaginatedResponse is used when returning lists of records.
type PaginatedResponse struct {
	Success    bool       `json:"success"`
	Message    string     `json:"message,omitempty"`
	Data       any        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// OK sends a successful response.
func OK(c *gin.Context, message string, data any) {
	c.JSON(200, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Created sends a response when a resource is created.
func Created(c *gin.Context, message string, data any) {
	c.JSON(201, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// NoContent sends a successful response without a body.
func NoContent(c *gin.Context) {
	c.Status(204)
}

// Paginated sends a successful paginated response.
func Paginated(
	c *gin.Context,
	message string,
	data any,
	pagination Pagination,
) {
	c.JSON(200, PaginatedResponse{
		Success:    true,
		Message:    message,
		Data:       data,
		Pagination: pagination,
	})
}
