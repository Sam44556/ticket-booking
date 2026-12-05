package routes

import (
	"github.com/gin-gonic/gin"

	paymenthandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/payment"
)

func registerPaymentRoutes(
	router *gin.RouterGroup,
	handler *paymenthandler.Handler,
) {
	payments := router.Group("/payments")

	// Customer operations
	payments.POST("", handler.Create)
	payments.GET("/:id", handler.Get)
	payments.POST("/:id/process", handler.Process)
	payments.POST("/:id/refund", handler.Refund)

	// List payments for a booking
	router.GET("/bookings/:bookingId/payments", handler.List)
}
