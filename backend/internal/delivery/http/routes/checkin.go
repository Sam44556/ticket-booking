package routes

import (
	"github.com/gin-gonic/gin"

	checkinhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/checkin"
)

func registerCheckInRoutes(
	router *gin.RouterGroup,
	handler *checkinhandler.Handler,
) {
	checkins := router.Group("/check-ins")

	// Scanner operations
	checkins.POST("/scan", handler.ScanTicket)
	checkins.GET("/:ticketId", handler.GetCheckIn)
	checkins.GET("", handler.ListCheckIns)
}
