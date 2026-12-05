package routes

import (
	"github.com/gin-gonic/gin"

	bookinghandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/booking"
)

func registerBookingRoutes(
	router *gin.RouterGroup,
	handler *bookinghandler.Handler,
) {
	bookings := router.Group("/bookings")

	// Customer operations
	bookings.POST("", handler.Create)
	bookings.GET("", handler.List)
	bookings.GET("/:id", handler.Get)
	bookings.POST("/:id/cancel", handler.Cancel)
}
