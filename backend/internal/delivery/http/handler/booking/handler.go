package booking

import (
	"errors"
	"log"
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/booking"
	bookingdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	create *booking.CreateUseCase
	get    *booking.GetUseCase
	list   *booking.ListUseCase
	cancel *booking.CancelUseCase
}

func NewHandler(
	create *booking.CreateUseCase,
	get *booking.GetUseCase,
	list *booking.ListUseCase,
	cancel *booking.CancelUseCase,
) *Handler {
	return &Handler{
		create: create,
		get:    get,
		list:   list,
		cancel: cancel,
	}
}

// Create godoc
// @Summary      Create a booking
// @Description  Creates a new booking and reserves tickets. Supports authenticated and guest booking.
// @Tags         Bookings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body bookingdto.CreateBookingRequest true "Booking details"
// @Success      201 {object} response.SuccessResponse{data=bookingdto.BookingResponse} "Booking created successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data, event not available, ticket not available, or insufficient tickets"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Event or ticket type not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /bookings [post]
func (h *Handler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req bookingdto.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	var items []booking.CreateItemInput
	for _, item := range req.Items {
		items = append(items, booking.CreateItemInput{
			TicketTypeID: item.TicketTypeID,
			Quantity:     item.Quantity,
		})
	}

	input := booking.CreateInput{
		CustomerUserID: userID,
		EventID:        req.EventID,
		BuyerName:      req.BuyerName,
		BuyerEmail:     req.BuyerEmail,
		BuyerPhone:     req.BuyerPhone,
		IdempotencyKey: req.IdempotencyKey,
		Items:          items,
	}

	newBooking, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrIdempotencyKeyRequired):
			response.ValidationFail(c, "Idempotency key required")
		case errors.Is(err, booking.ErrEventNotFound):
			response.NotFound(c, "Event not found")
		case errors.Is(err, booking.ErrEventNotAvailable):
			response.Fail(c, http.StatusBadRequest, "EVENT_NOT_AVAILABLE", "Event is not published or available for booking")
		case errors.Is(err, booking.ErrTicketTypeNotFound):
			response.NotFound(c, "Ticket type not found")
		case errors.Is(err, ticketdomain.ErrExceedsMaxPerOrder):
			response.Fail(c, http.StatusBadRequest, "EXCEEDS_MAX_PER_ORDER", "Selected quantity exceeds the maximum allowed per order")
		case errors.Is(err, ticketdomain.ErrSalesPeriodClosed):
			response.Fail(c, http.StatusBadRequest, "SALES_PERIOD_CLOSED", "Ticket sales are not currently open for this ticket type")
		case errors.Is(err, ticketdomain.ErrTicketTypeInactive):
			response.Fail(c, http.StatusBadRequest, "TICKET_INACTIVE", "This ticket type is currently inactive")
		case errors.Is(err, booking.ErrTicketNotAvailable):
			response.Fail(c, http.StatusBadRequest, "TICKET_NOT_AVAILABLE", "Ticket is not available for sale")
		case errors.Is(err, booking.ErrInsufficientTickets):
			response.Fail(c, http.StatusBadRequest, "INSUFFICIENT_TICKETS", "Not enough tickets remaining")
		case errors.Is(err, booking.ErrInvalidInput):
			response.ValidationFail(c, err.Error())
		default:
			log.Printf("booking handler create error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := mapBookingToResponse(newBooking)
	response.Created(c, "Booking created successfully", res)
}

// Get godoc
// @Summary      Get booking by ID
// @Description  Returns detailed booking information with items
// @Tags         Bookings
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Booking ID"
// @Success      200 {object} response.SuccessResponse{data=bookingdto.BookingResponse} "Booking retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Booking ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied"
// @Failure      404 {object} response.ErrorResponse "Booking not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /bookings/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookingID := c.Param("id")
	if bookingID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Booking ID required")
		return
	}

	bkg, err := h.get.Execute(c.Request.Context(), userID, bookingID)
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrBookingNotFound), errors.Is(err, bookingdomain.ErrBookingNotFound):
			response.NotFound(c, "Booking not found")
		case errors.Is(err, booking.ErrUnauthorized):
			response.Forbidden(c, "Access denied")
		default:
			log.Printf("booking handler get error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := mapBookingToResponse(bkg)
	response.OK(c, "Booking retrieved successfully", res)
}

// List godoc
// @Summary      List my bookings
// @Description  Returns all bookings for the authenticated user
// @Tags         Bookings
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=[]bookingdto.BookingResponse} "Bookings retrieved successfully"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /bookings [get]
func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookings, err := h.list.Execute(c.Request.Context(), userID)
	if err != nil {
		log.Printf("booking handler list error: %v", err)
		response.InternalServerError(c)
		return
	}

	items := make([]bookingdto.BookingResponse, 0, len(bookings))
	for _, bkg := range bookings {
		items = append(items, mapBookingToResponse(bkg))
	}

	response.OK(c, "Bookings retrieved successfully", items)
}

// Cancel godoc
// @Summary      Cancel booking
// @Description  Cancels a pending booking and releases reserved tickets
// @Tags         Bookings
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Booking ID"
// @Success      200 {object} response.SuccessResponse{data=bookingdto.BookingResponse} "Booking cancelled successfully"
// @Failure      400 {object} response.ErrorResponse "Booking ID required or cannot cancel confirmed booking"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied"
// @Failure      404 {object} response.ErrorResponse "Booking not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /bookings/{id}/cancel [post]
func (h *Handler) Cancel(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookingID := c.Param("id")
	if bookingID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Booking ID required")
		return
	}

	err := h.cancel.Execute(c.Request.Context(), userID, bookingID)
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrBookingNotFound), errors.Is(err, bookingdomain.ErrBookingNotFound):
			response.NotFound(c, "Booking not found")
		case errors.Is(err, booking.ErrUnauthorized):
			response.Forbidden(c, "Access denied")
		case errors.Is(err, bookingdomain.ErrBookingCannotBeCancelled):
			response.Fail(c, http.StatusBadRequest, "NOT_CANCELLABLE", "Booking cannot be cancelled in current status")
		default:
			log.Printf("booking handler cancel error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	response.NoContent(c)
}

func mapBookingToResponse(bkg *bookingdomain.Booking) bookingdto.BookingResponse {
	items := make([]bookingdto.BookingItemResponse, 0, len(bkg.Items))
	for _, item := range bkg.Items {
		items = append(items, bookingdto.BookingItemResponse{
			ID:           item.ID,
			TicketTypeID: item.TicketTypeID,
			Quantity:     item.Quantity,
			UnitPrice:    item.UnitPrice,
			Subtotal:     item.Subtotal,
		})
	}

	var customerUserIDPtr *string
	if bkg.CustomerUserID != "" {
		customerUserIDPtr = &bkg.CustomerUserID
	}

	return bookingdto.BookingResponse{
		ID:               bkg.ID,
		BookingReference: bkg.BookingReference,
		EventID:          bkg.EventID,
		CustomerUserID:   customerUserIDPtr,
		BuyerName:        bkg.BuyerName,
		BuyerEmail:       bkg.BuyerEmail,
		BuyerPhone:       bkg.BuyerPhone,
		SalesChannel:     "online",
		TotalAmount:      bkg.TotalAmount,
		Currency:         "ETB",
		Status:           string(bkg.Status),
		ExpiresAt:        bkg.ExpiresAt,
		CreatedAt:        bkg.CreatedAt,
		UpdatedAt:        bkg.UpdatedAt,
		Items:            items,
	}
}

