package booking

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/booking"
	bookingdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/booking"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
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

// Create handles POST /bookings
func (h *Handler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req bookingdto.CreateRequest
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
		if err == booking.ErrIdempotencyKeyRequired {
			response.ValidationFail(c, "Idempotency key required")
			return
		}
		if err == booking.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == booking.ErrEventNotAvailable {
			response.Fail(c, http.StatusBadRequest, "Event not available for booking", nil)
			return
		}
		if err == booking.ErrTicketTypeNotFound {
			response.NotFound(c, "Ticket type not found")
			return
		}
		if err == booking.ErrTicketNotAvailable {
			response.Fail(c, http.StatusBadRequest, "Ticket not available", nil)
			return
		}
		if err == booking.ErrInsufficientTickets {
			response.Fail(c, http.StatusBadRequest, "Insufficient tickets available", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := mapBookingToResponse(newBooking)
	response.Created(c, res)
}

// Get handles GET /bookings/:id
func (h *Handler) Get(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookingID := c.Param("id")
	if bookingID == "" {
		response.Fail(c, http.StatusBadRequest, "Booking ID required", nil)
		return
	}

	bkg, err := h.get.Execute(c.Request.Context(), userID, bookingID)
	if err != nil {
		if err == booking.ErrBookingNotFound {
			response.NotFound(c, "Booking not found")
			return
		}
		if err == booking.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := mapBookingToResponse(bkg)
	response.OK(c, res)
}

// List handles GET /bookings
func (h *Handler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookings, err := h.list.Execute(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	var items []bookingdto.BookingResponse
	for _, bkg := range bookings {
		items = append(items, mapBookingToResponse(bkg))
	}

	response.OK(c, items)
}

// Cancel handles POST /bookings/:id/cancel
func (h *Handler) Cancel(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookingID := c.Param("id")
	if bookingID == "" {
		response.Fail(c, http.StatusBadRequest, "Booking ID required", nil)
		return
	}

	err := h.cancel.Execute(c.Request.Context(), userID, bookingID)
	if err != nil {
		if err == booking.ErrBookingNotFound {
			response.NotFound(c, "Booking not found")
			return
		}
		if err == booking.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == bookingdomain.ErrInvalidStatus {
			response.Fail(c, http.StatusBadRequest, "Booking cannot be cancelled in current status", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.NoContent(c)
}

func mapBookingToResponse(bkg *bookingdomain.Booking) bookingdto.BookingResponse {
	var items []bookingdto.BookingItemResponse
	for _, item := range bkg.Items {
		items = append(items, bookingdto.BookingItemResponse{
			ID:           item.ID,
			TicketTypeID: item.TicketTypeID,
			Quantity:     item.Quantity,
			UnitPrice:    item.UnitPrice,
			Subtotal:     item.Subtotal,
		})
	}

	return bookingdto.BookingResponse{
		ID:               bkg.ID,
		BookingReference: bkg.BookingReference,
		EventID:          bkg.EventID,
		CustomerUserID:   bkg.CustomerUserID,
		BuyerName:        bkg.BuyerName,
		BuyerEmail:       bkg.BuyerEmail,
		BuyerPhone:       bkg.BuyerPhone,
		TotalAmount:      bkg.TotalAmount,
		Status:           string(bkg.Status),
		IdempotencyKey:   bkg.IdempotencyKey,
		ExpiresAt:        bkg.ExpiresAt,
		CreatedAt:        bkg.CreatedAt,
		UpdatedAt:        bkg.UpdatedAt,
		Items:            items,
	}
}
