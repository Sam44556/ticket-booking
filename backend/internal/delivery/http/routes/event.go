package routes

import (
	"github.com/gin-gonic/gin"

	eventhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/event"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

// Public event routes (browsing)
func registerPublicEventRoutes(
	router *gin.RouterGroup,
	handler *eventhandler.Handler,
) {
	events := router.Group("/events")

	// Public browsing - anyone can view published events
	events.GET("", handler.List)
	events.GET("/:id", handler.Get)
}

// Protected event routes (organizer management)
func registerProtectedEventRoutes(
	router *gin.RouterGroup,
	handler *eventhandler.Handler,
) {
	events := router.Group("/events")
	events.Use(middleware.RequireRoles("organizer"))

	// Organizer operations
	events.POST("", handler.Create)
	events.PUT("/:id", handler.Update)
	events.DELETE("/:id", handler.Delete)
	events.POST("/:id/publish", handler.Publish)
	events.POST("/:id/cancel", handler.Cancel)

	router.GET("/organizer/events", middleware.RequireRoles("organizer"), handler.ListMine)
}
