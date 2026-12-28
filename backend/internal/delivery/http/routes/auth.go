package routes

import (
	"github.com/gin-gonic/gin"

	authhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/auth"
)

func registerAuthRoutes(
	router *gin.RouterGroup,
	handler *authhandler.Handler,
) {
	auth := router.Group("/auth")

	// Public routes
	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)
}

func registerProtectedAuthRoutes(
	router *gin.RouterGroup,
	handler *authhandler.Handler,
) {
	auth := router.Group("/auth")

	// Protected routes
	auth.GET("/profile", handler.GetProfile)
	auth.POST("/refresh", handler.RefreshToken)
}
