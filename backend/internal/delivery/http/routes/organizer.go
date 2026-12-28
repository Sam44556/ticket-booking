package routes

import (
	"github.com/gin-gonic/gin"

	organizerhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/organizer"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

func registerOrganizerRoutes(
	router *gin.RouterGroup,
	handler *organizerhandler.Handler,
) {
	organizers := router.Group("/organizers")

	// Any authenticated user can register as organizer
	organizers.POST("/register", handler.Register)

	// Get own organizer account
	organizers.GET("/me", handler.GetMyOrganizer)

	// Update own organizer account
	organizers.PUT("/me", handler.Update)

	// Admin-only routes
	admin := organizers.Group("")
	admin.Use(middleware.RequireRoles("admin"))

	admin.GET("/pending", handler.ListPending)
	admin.GET("/:id", handler.GetOrganizer)
	admin.POST("/:id/approve", handler.Approve)
	admin.POST("/:id/reject", handler.Reject)
}
