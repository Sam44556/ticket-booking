package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	// Application layer
	adminapp "github.com/Sam44556/ticket-booking/backend/internal/application/admin"
	authapp "github.com/Sam44556/ticket-booking/backend/internal/application/auth"
	bookingapp "github.com/Sam44556/ticket-booking/backend/internal/application/booking"
	checkinapp "github.com/Sam44556/ticket-booking/backend/internal/application/checkin"
	eventapp "github.com/Sam44556/ticket-booking/backend/internal/application/event"
	organizerapp "github.com/Sam44556/ticket-booking/backend/internal/application/organizer"
	paymentapp "github.com/Sam44556/ticket-booking/backend/internal/application/payment"
	payoutapp "github.com/Sam44556/ticket-booking/backend/internal/application/payout"
	posapp "github.com/Sam44556/ticket-booking/backend/internal/application/pos"
	ticketapp "github.com/Sam44556/ticket-booking/backend/internal/application/ticket"

	// Config
	"github.com/Sam44556/ticket-booking/backend/internal/config"

	// Handlers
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

	// Middleware & Routes
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/routes"

	// Infrastructure
	"github.com/Sam44556/ticket-booking/backend/internal/infrastructure/database"
	adminpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/admin"
	bookingpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/booking"
	checkinpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/checkin"
	eventpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/event"
	organizerpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/organizer"
	paymentpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/payment"
	payoutpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/payout"
	pospersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/pos"
	ticketpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/ticket"
	userpersistence "github.com/Sam44556/ticket-booking/backend/internal/infrastructure/persistence/user"
	"github.com/Sam44556/ticket-booking/backend/internal/infrastructure/security"

	// Domain types
	payment "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"

	// Swagger docs
	_ "github.com/Sam44556/ticket-booking/backend/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Ticket Booking API
// @version         1.0
// @description     REST API for an event ticket booking and management system.
// @description     Supports attendees, organizers, POS operators, scanners, and administrators.
//
// @contact.name   Brothers IT PLC
// @contact.email  support@brothersit.com
//
// @host      localhost:8080
// @BasePath  /api
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT token with the Bearer prefix. Example: Bearer eyJhbGciOi...
func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Connect to PostgreSQL
	ctx := context.Background()
	db, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("✅ Connected to PostgreSQL database")

	if _, err := db.Exec(ctx, "ALTER TABLE organizers ADD COLUMN IF NOT EXISTS verification_document TEXT"); err != nil {
		log.Printf("⚠️ Could not ensure verification_document column: %v", err)
	}

	// 3. Create JWT service
	jwtService := security.NewJWTService(cfg.JWTSecret, 24*time.Hour)

	// 4. Create repositories
	adminRepo := adminpersistence.NewAdminRepository(db)
	userRepo := userpersistence.NewUserRepository(db)
	organizerRepo := organizerpersistence.NewOrganizerRepository(db)
	eventRepo := eventpersistence.NewEventRepository(db)
	ticketRepo := ticketpersistence.NewTicketRepository(db)
	bookingRepo := bookingpersistence.NewBookingRepository(db)
	paymentRepo := paymentpersistence.NewPaymentRepository(db)
	posRepo := pospersistence.NewStaffRepository(db)
	checkinRepo := checkinpersistence.NewCheckInRepository(db)
	payoutRepo := payoutpersistence.NewPayoutRepository(db)

	// 5. Create transaction managers
	bookingTx := bookingpersistence.NewBookingTransaction(db)
	paymentTx := paymentpersistence.NewPaymentTransactionManager(db)
	checkinTx := checkinpersistence.NewCheckInTransaction(db)
	payoutTx := payoutpersistence.NewPayoutTransactionManager(db)
	posTx := pospersistence.NewPOSTransactionManager(db)

	// 6. Create payment processor (simulated for assessment)
	paymentProcessor := &SimulatedPaymentProcessor{}

	// 7. Create reference generators
	payoutRefGen := &SimpleReferenceGenerator{prefix: "PO"}
	cashRefGen := &SimpleReferenceGenerator{prefix: "CASH"}

	// 8. Create application use cases

	// Auth use cases
	getAdminStatsUseCase := adminapp.NewGetStatsUseCase(adminRepo)
	registerUseCase := authapp.NewRegisterUseCase(userRepo)
	loginUseCase := authapp.NewLoginUseCase(userRepo, jwtService)
	refreshTokenUseCase := authapp.NewRefreshTokenUseCase(userRepo, jwtService)
	getProfileUseCase := authapp.NewGetProfileUseCase(userRepo)

	// Organizer use cases
	registerOrganizerUseCase := organizerapp.NewRegisterUseCase(organizerRepo, userRepo)
	listPendingOrganizersUseCase := organizerapp.NewListPendingUseCase(organizerRepo, userRepo)
	getMyOrganizerUseCase := organizerapp.NewGetMyOrganizerUseCase(organizerRepo)
	getOrganizerUseCase := organizerapp.NewGetOrganizerUseCase(organizerRepo, userRepo)
	updateOrganizerUseCase := organizerapp.NewUpdateUseCase(organizerRepo)
	approveOrganizerUseCase := organizerapp.NewApproveUseCase(organizerRepo, userRepo)
	rejectOrganizerUseCase := organizerapp.NewRejectUseCase(organizerRepo, userRepo)

	// Event use cases
	createEventUseCase := eventapp.NewCreateUseCase(eventRepo, organizerRepo)
	getEventUseCase := eventapp.NewGetUseCase(eventRepo, organizerRepo)
	listEventUseCase := eventapp.NewListUseCase(eventRepo, organizerRepo)
	updateEventUseCase := eventapp.NewUpdateUseCase(eventRepo, organizerRepo)
	publishEventUseCase := eventapp.NewPublishUseCase(eventRepo, organizerRepo)
	cancelEventUseCase := eventapp.NewCancelUseCase(eventRepo, organizerRepo)
	deleteEventUseCase := eventapp.NewDeleteUseCase(eventRepo, organizerRepo)

	// Ticket use cases
	createTicketUseCase := ticketapp.NewCreateUseCase(ticketRepo, eventRepo, organizerRepo)
	getTicketUseCase := ticketapp.NewGetUseCase(ticketRepo, eventRepo, organizerRepo)
	listTicketUseCase := ticketapp.NewListUseCase(ticketRepo, eventRepo, organizerRepo)
	updateTicketUseCase := ticketapp.NewUpdateUseCase(ticketRepo, eventRepo, organizerRepo)
	deleteTicketUseCase := ticketapp.NewDeleteUseCase(ticketRepo, eventRepo, organizerRepo)

	// Booking use cases
	createBookingUseCase := bookingapp.NewCreateUseCase(bookingRepo, eventRepo, ticketRepo, bookingTx)
	getBookingUseCase := bookingapp.NewGetUseCase(bookingRepo)
	listBookingUseCase := bookingapp.NewListUseCase(bookingRepo)
	cancelBookingUseCase := bookingapp.NewCancelUseCase(bookingRepo, bookingTx)

	// Payment use cases
	createPaymentUseCase := paymentapp.NewCreatePaymentUseCase(paymentRepo, bookingRepo)
	processPaymentUseCase := paymentapp.NewProcessPaymentUseCase(paymentRepo, bookingRepo, paymentTx, paymentProcessor)
	getPaymentUseCase := paymentapp.NewGetPaymentUseCase(paymentRepo)
	listPaymentsUseCase := paymentapp.NewListPaymentsUseCase(paymentRepo)
	refundPaymentUseCase := paymentapp.NewRefundPaymentUseCase(paymentRepo, paymentTx)

	// POS use cases
	assignStaffUseCase := posapp.NewAssignStaffUseCase(userRepo, organizerRepo, posRepo)
	listStaffUseCase := posapp.NewListStaffUseCase(organizerRepo, posRepo, userRepo)
	updateStaffRoleUseCase := posapp.NewUpdateStaffRoleUseCase(organizerRepo, posRepo, userRepo)
	removeStaffUseCase := posapp.NewRemoveStaffUseCase(organizerRepo, posRepo)
	sellTicketsUseCase := posapp.NewSellTicketsUseCase(userRepo, organizerRepo, eventRepo, posRepo, posTx, cashRefGen)
	listPOSEventsUseCase := posapp.NewListOperatorEventsUseCase(posRepo)
	listPOSSalesUseCase := posapp.NewListOperatorSalesUseCase(posRepo)

	// Check-in use cases
	scanTicketUseCase := checkinapp.NewScanTicketUseCase(ticketRepo, posRepo, checkinTx)
	getCheckInUseCase := checkinapp.NewGetCheckInUseCase(checkinRepo)
	listCheckInsUseCase := checkinapp.NewListCheckInsUseCase(checkinRepo)
	listScannerEventsUseCase := checkinapp.NewListScannerEventsUseCase(posRepo)

	// Payout use cases
	requestPayoutUseCase := payoutapp.NewRequestPayoutUseCase(organizerRepo, payoutRepo, payoutTx, payoutRefGen)
	getOrganizerBalanceUseCase := payoutapp.NewGetOrganizerBalanceUseCase(organizerRepo, payoutRepo)
	getPayoutUseCase := payoutapp.NewGetPayoutUseCase(organizerRepo, payoutRepo)
	listPayoutsUseCase := payoutapp.NewListPayoutsUseCase(organizerRepo, payoutRepo)
	approvePayoutUseCase := payoutapp.NewApprovePayoutUseCase(userRepo, payoutRepo, payoutTx)
	rejectPayoutUseCase := payoutapp.NewRejectPayoutUseCase(userRepo, payoutRepo, payoutTx)
	markPayoutPaidUseCase := payoutapp.NewMarkPayoutPaidUseCase(userRepo, payoutRepo, payoutTx)
	markPayoutFailedUseCase := payoutapp.NewMarkPayoutFailedUseCase(userRepo, payoutRepo, payoutTx)

	// 9. Create HTTP handlers
	adminHandler := adminhandler.NewHandler(getAdminStatsUseCase)
	authHandler := authhandler.NewHandler(registerUseCase, loginUseCase, refreshTokenUseCase, getProfileUseCase)
	organizerHandler := organizerhandler.NewHandler(
		registerOrganizerUseCase,
		listPendingOrganizersUseCase,
		getMyOrganizerUseCase,
		getOrganizerUseCase,
		updateOrganizerUseCase,
		approveOrganizerUseCase,
		rejectOrganizerUseCase,
	)
	eventHandler := eventhandler.NewHandler(
		createEventUseCase,
		getEventUseCase,
		listEventUseCase,
		updateEventUseCase,
		publishEventUseCase,
		cancelEventUseCase,
		deleteEventUseCase,
	)
	ticketHandler := tickethandler.NewHandler(
		createTicketUseCase,
		getTicketUseCase,
		listTicketUseCase,
		ticketapp.NewListBookingTicketsUseCase(ticketRepo),
		updateTicketUseCase,
		deleteTicketUseCase,
	)
	bookingHandler := bookinghandler.NewHandler(
		createBookingUseCase,
		getBookingUseCase,
		listBookingUseCase,
		cancelBookingUseCase,
	)
	paymentHandler := paymenthandler.NewHandler(
		createPaymentUseCase,
		processPaymentUseCase,
		getPaymentUseCase,
		listPaymentsUseCase,
		refundPaymentUseCase,
	)
	posHandler := poshandler.NewHandler(
		assignStaffUseCase,
		listStaffUseCase,
		updateStaffRoleUseCase,
		removeStaffUseCase,
		sellTicketsUseCase,
		listPOSEventsUseCase,
		listPOSSalesUseCase,
	)
	checkinHandler := checkinhandler.NewHandler(
		scanTicketUseCase,
		getCheckInUseCase,
		listCheckInsUseCase,
		listScannerEventsUseCase,
	)
	payoutHandler := payouthandler.NewHandler(
		requestPayoutUseCase,
		getOrganizerBalanceUseCase,
		getPayoutUseCase,
		listPayoutsUseCase,
		approvePayoutUseCase,
		rejectPayoutUseCase,
		markPayoutPaidUseCase,
		markPayoutFailedUseCase,
	)

	// 10. Create Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Global middleware
	router.Use(gin.Logger())
	router.Use(middleware.RecoveryMiddleware())

	// CORS middleware - allow frontend to call backend
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "ticket-booking-api",
		})
	})

	// Swagger documentation endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 11. Register routes
	routes.Register(
		router,
		routes.Handlers{
			Admin:     adminHandler,
			Auth:      authHandler,
			Organizer: organizerHandler,
			Event:     eventHandler,
			Ticket:    ticketHandler,
			Booking:   bookingHandler,
			Payment:   paymentHandler,
			POS:       posHandler,
			CheckIn:   checkinHandler,
			Payout:    payoutHandler,
		},
		routes.Dependencies{
			JWTVerifier: jwtService,
		},
	)

	// 12. Start HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Ticket Booking API server running on port %s", cfg.AppPort)
		log.Printf("📍 Health check: http://localhost:%s/health", cfg.AppPort)
		log.Printf("📍 API base URL: http://localhost:%s/api", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 13. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server exited gracefully")
}

// SimulatedPaymentProcessor simulates online payment results for the assessment.
type SimulatedPaymentProcessor struct{}

func (m *SimulatedPaymentProcessor) Process(ctx context.Context, amount int64, method payment.Method) (bool, error) {
	log.Printf("Processing simulated payment: amount=%d, method=%v", amount, method)
	return true, nil
}

// SimpleReferenceGenerator generates unique references with a prefix
type SimpleReferenceGenerator struct {
	prefix string
}

func (g *SimpleReferenceGenerator) Generate() (string, error) {
	timestamp := time.Now().UnixNano()
	return g.prefix + "-" + time.Now().Format("20060102") + "-" + string(rune(timestamp%10000)), nil
}
