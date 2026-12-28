package routes

import (
	"github.com/gin-gonic/gin"

	poshandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/pos"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

func registerPOSRoutes(
	router *gin.RouterGroup,
	handler *poshandler.Handler,
) {
	pos := router.Group("/pos")

	// Organizer staff management
	staff := pos.Group("/staff")
	staff.Use(middleware.RequireRoles("organizer"))

	staff.POST("", handler.AssignStaff)
	staff.GET("", handler.ListStaff)
	staff.PUT("/:id/role", handler.UpdateStaffRole)
	staff.DELETE("/:id", handler.RemoveStaff)

	// POS operator endpoints
	operator := pos.Group("")
	operator.Use(middleware.RequireRoles("pos_operator"))

	operator.GET("/events", handler.ListEvents)
	operator.GET("/my-sales", handler.ListMySales)
	operator.POST("/sales", handler.SellTickets)
}
