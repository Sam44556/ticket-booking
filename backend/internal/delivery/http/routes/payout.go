package routes

import (
	"github.com/gin-gonic/gin"

	payouthandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/payout"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

func registerPayoutRoutes(
	router *gin.RouterGroup,
	handler *payouthandler.Handler,
) {
	payouts := router.Group("/payouts")

	// Organizer operations
	organizer := payouts.Group("")
	organizer.Use(middleware.RequireRoles("organizer"))

	organizer.GET("/balance", handler.GetOrganizerBalance)
	organizer.POST("", handler.RequestPayout)
	organizer.GET("", handler.ListPayouts)
	organizer.GET("/:id", handler.GetPayout)

	// Admin operations
	admin := payouts.Group("/admin")
	admin.Use(middleware.RequireRoles("admin"))

	admin.POST("/:id/approve", handler.ApprovePayout)
	admin.POST("/:id/reject", handler.RejectPayout)
	admin.POST("/:id/mark-paid", handler.MarkPaid)
	admin.POST("/:id/mark-failed", handler.MarkFailed)
}
