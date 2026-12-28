package routes

import (
	"github.com/gin-gonic/gin"

	checkinhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/checkin"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

func registerCheckInRoutes(
	router *gin.RouterGroup,
	handler *checkinhandler.Handler,
) {
	scannerRole := middleware.RequireRoles("scanner")

	router.GET("/scanner/events", scannerRole, handler.ListEvents)

	checkins := router.Group("/check-ins")
	checkins.Use(scannerRole)

	// Scanner operations
	checkins.POST("/scan", handler.ScanTicket)
	checkins.GET("/:ticketId", handler.GetCheckIn)
	checkins.GET("", handler.ListCheckIns)
}
