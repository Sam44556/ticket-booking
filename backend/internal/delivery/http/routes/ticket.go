package routes

import (
	"github.com/gin-gonic/gin"

	tickethandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/ticket"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

// Public ticket routes (browsing)
func registerPublicTicketRoutes(
	router *gin.RouterGroup,
	handler *tickethandler.Handler,
) {
	// Public browsing of ticket types for an event
	router.GET("/events/:id/tickets", handler.List)
	router.GET("/tickets/:id", handler.Get)
}

// Protected ticket routes (organizer management)
func registerProtectedTicketRoutes(
	router *gin.RouterGroup,
	handler *tickethandler.Handler,
) {
	router.GET("/bookings/:id/tickets", handler.ListBookingTickets)

	tickets := router.Group("/events/:id/tickets")
	tickets.Use(middleware.RequireRoles("organizer"))

	// Organizer operations
	tickets.POST("", handler.Create)

	// Individual ticket operations
	ticketOps := router.Group("/tickets")
	ticketOps.Use(middleware.RequireRoles("organizer"))

	ticketOps.PUT("/:id", handler.Update)
	ticketOps.DELETE("/:id", handler.Delete)
}
