package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Sam44556/ticket-booking/backend/internal/application/auth"
	adminhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/admin"
	authhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/auth"
	bookinghandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/booking"
	checkinhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/checkin"
	eventhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/event"
	organizerhandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/organizer"
	paymenthandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/payment"
	payouthandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/payout"
	poshandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/pos"
	tickethandler "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/handler/ticket"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
)

type Handlers struct {
	Admin     *adminhandler.Handler
	Auth      *authhandler.Handler
	Organizer *organizerhandler.Handler
	Event     *eventhandler.Handler
	Ticket    *tickethandler.Handler
	Booking   *bookinghandler.Handler
	Payment   *paymenthandler.Handler
	POS       *poshandler.Handler
	CheckIn   *checkinhandler.Handler
	Payout    *payouthandler.Handler
}

type Dependencies struct {
	JWTVerifier auth.TokenVerifier
}

func Register(
	router *gin.Engine,
	handlers Handlers,
	deps Dependencies,
) {
	// API v1 routes
	api := router.Group("/api")

	// Public routes
	registerAuthRoutes(api, handlers.Auth)

	publicOptionalAuth := api.Group("")
	publicOptionalAuth.Use(middleware.OptionalAuthMiddleware(deps.JWTVerifier))
	registerPublicEventRoutes(publicOptionalAuth, handlers.Event)
	registerPublicTicketRoutes(publicOptionalAuth, handlers.Ticket)

	// Protected routes (require valid JWT)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(deps.JWTVerifier))

	registerProtectedAuthRoutes(protected, handlers.Auth)
	registerAdminRoutes(protected, handlers.Admin)
	registerOrganizerRoutes(protected, handlers.Organizer)
	registerProtectedEventRoutes(protected, handlers.Event)
	registerProtectedTicketRoutes(protected, handlers.Ticket)
	registerBookingRoutes(protected, handlers.Booking)
	registerPaymentRoutes(protected, handlers.Payment)
	registerPOSRoutes(protected, handlers.POS)
	registerCheckInRoutes(protected, handlers.CheckIn)
	registerPayoutRoutes(protected, handlers.Payout)
}
