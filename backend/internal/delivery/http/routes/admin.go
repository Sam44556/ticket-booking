package routes

import (
	"github.com/gin-gonic/gin"

	adminhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/admin"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

func registerAdminRoutes(
	router *gin.RouterGroup,
	handler *adminhandler.Handler,
) {
	if handler == nil {
		return
	}

	admin := router.Group("/admin")
	admin.Use(middleware.RequireRoles("admin"))

	admin.GET("/stats", handler.GetStats)
}
