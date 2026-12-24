package ticket

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/ticket"
	ticketdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/ticket"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	create      *ticket.CreateUseCase
	get         *ticket.GetUseCase
	list        *ticket.ListUseCase
	listBooking *ticket.ListBookingTicketsUseCase
	update      *ticket.UpdateUseCase
	delete      *ticket.DeleteUseCase
}

func NewHandler(
	create *ticket.CreateUseCase,
	get *ticket.GetUseCase,
	list *ticket.ListUseCase,
	listBooking *ticket.ListBookingTicketsUseCase,
	update *ticket.UpdateUseCase,
	delete *ticket.DeleteUseCase,
) *Handler {
	return &Handler{
		create:      create,
		get:         get,
		list:        list,
		listBooking: listBooking,
		update:      update,
		delete:      delete,
	}
}

func (h *Handler) ListBookingTickets(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}
	bookingID := c.Param("id")
	tickets, err := h.listBooking.Execute(c.Request.Context(), bookingID, userID)
	if err != nil {
		if err == ticket.ErrBookingTicketsNotFound {
			response.NotFound(c, "Booking tickets not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	items := make([]ticketdto.IssuedTicketResponse, 0, len(tickets))
	for _, issued := range tickets {
		items = append(items, ticketdto.IssuedTicketResponse{
			ID:            issued.ID,
			BookingID:     issued.BookingID,
			BookingItemID: issued.BookingItemID,
			EventID:       issued.EventID,
			TicketTypeID:  issued.TicketTypeID,
			QRCode:        issued.QRCode,
			Status:        issued.Status,
			IssuedAt:      issued.IssuedAt,
		})
	}
	response.OK(c, "Booking tickets retrieved successfully", items)
}

// Create godoc
// @Summary      Create ticket type
// @Description  Creates a new ticket type for an event. Must be event organizer.
// @Tags         Ticket Types
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body ticketdto.CreateTicketTypeRequest true "Ticket type details"
// @Success      201 {object} response.SuccessResponse{data=ticketdto.TicketTypeResponse} "Ticket type created successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only event organizer can create ticket types"
// @Failure      404 {object} response.ErrorResponse "Event or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /tickets [post]
func (h *Handler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("eventId")
	if eventID == "" {
		eventID = c.Param("id")
	}
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Event ID required")
		return
	}

	var req ticketdto.CreateTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := ticket.CreateInput{
		UserID:  userID,
		EventID: eventID,
		Name:    req.Name, Description: req.Description,
		Price:         req.Price,
		QuantityTotal: req.QuantityTotal,
		MaxPerOrder:   req.MaxPerOrder,
		SalesStartsAt: req.SalesStartsAt,
		SalesEndsAt:   req.SalesEndsAt,
	}

	newTicket, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		if err == ticket.ErrUnauthorized {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == ticket.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := ticketdto.TicketTypeResponse{
		ID:      newTicket.ID,
		EventID: newTicket.EventID,
		Name:    newTicket.Name, Description: newTicket.Description,
		Price:            newTicket.Price,
		QuantityTotal:    newTicket.QuantityTotal,
		QuantitySold:     newTicket.QuantitySold,
		QuantityReserved: newTicket.QuantityReserved,
		MaxPerOrder:      newTicket.MaxPerOrder,
		SalesStartsAt:    newTicket.SalesStartsAt,
		SalesEndsAt:      newTicket.SalesEndsAt,
		IsActive:         newTicket.IsActive}

	response.Created(c, "Operation successful", res)
}

// Get godoc
// @Summary      Get ticket type by ID
// @Description  Returns detailed information about a specific ticket type
// @Tags         Ticket Types
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Ticket Type ID"
// @Success      200 {object} response.SuccessResponse{data=ticketdto.TicketTypeResponse} "Ticket type retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Ticket type ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Ticket type not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /tickets/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		userID = ""
	}

	ticketTypeID := c.Param("id")
	if ticketTypeID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Ticket type ID required")
		return
	}

	ticketType, err := h.get.Execute(c.Request.Context(), userID, ticketTypeID)
	if err != nil {
		if err == ticket.ErrUnauthorized {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == ticket.ErrTicketTypeNotFound {
			response.NotFound(c, "Ticket type not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := ticketdto.TicketTypeResponse{
		ID:      ticketType.ID,
		EventID: ticketType.EventID,
		Name:    ticketType.Name, Description: ticketType.Description,
		Price:            ticketType.Price,
		QuantityTotal:    ticketType.QuantityTotal,
		QuantitySold:     ticketType.QuantitySold,
		QuantityReserved: ticketType.QuantityReserved,
		MaxPerOrder:      ticketType.MaxPerOrder,
		SalesStartsAt:    ticketType.SalesStartsAt,
		SalesEndsAt:      ticketType.SalesEndsAt,
		IsActive:         ticketType.IsActive}

	response.OK(c, "Operation successful", res)
}

// List godoc
// @Summary      List ticket types
// @Description  Returns all ticket types for a specific event
// @Tags         Ticket Types
// @Produce      json
// @Security     BearerAuth
// @Param        event_id query string true "Event ID"
// @Success      200 {object} response.SuccessResponse{data=[]ticketdto.TicketTypeResponse} "Ticket types retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Event ID is required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /tickets [get]
func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		userID = ""
	}

	eventID := c.Param("eventId")
	if eventID == "" {
		eventID = c.Param("id")
	}
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Event ID required")
		return
	}

	tickets, err := h.list.Execute(c.Request.Context(), userID, eventID)
	if err != nil {
		if err == ticket.ErrUnauthorized {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == ticket.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	var items []ticketdto.TicketTypeResponse
	for _, t := range tickets {
		items = append(items, ticketdto.TicketTypeResponse{
			ID:      t.ID,
			EventID: t.EventID,
			Name:    t.Name, Description: t.Description,
			Price:            t.Price,
			QuantityTotal:    t.QuantityTotal,
			QuantitySold:     t.QuantitySold,
			QuantityReserved: t.QuantityReserved,
			MaxPerOrder:      t.MaxPerOrder,
			SalesStartsAt:    t.SalesStartsAt,
			SalesEndsAt:      t.SalesEndsAt,
			IsActive:         t.IsActive})
	}

	response.OK(c, "Operation successful", items)
}

// Update godoc
// @Summary      Update ticket type
// @Description  Updates ticket type details. Must be event organizer.
// @Tags         Ticket Types
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Ticket Type ID"
// @Param        request body ticketdto.UpdateTicketTypeRequest true "Updated ticket type details"
// @Success      200 {object} response.SuccessResponse{data=ticketdto.TicketTypeResponse} "Ticket type updated successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or ticket type ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only event organizer can update"
// @Failure      404 {object} response.ErrorResponse "Ticket type, event, or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /tickets/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	ticketTypeID := c.Param("id")
	if ticketTypeID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Ticket type ID required")
		return
	}

	var req ticketdto.UpdateTicketTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := ticket.UpdateInput{
		UserID:       userID,
		TicketTypeID: ticketTypeID,
		Name:         req.Name, Description: req.Description,
		Price:         req.Price,
		QuantityTotal: req.QuantityTotal,
		MaxPerOrder:   req.MaxPerOrder,
		SalesStartsAt: req.SalesStartsAt,
		SalesEndsAt:   req.SalesEndsAt,
		IsActive:      req.IsActive,
	}

	updatedTicket, err := h.update.Execute(c.Request.Context(), input)
	if err != nil {
		if err == ticket.ErrUnauthorized {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == ticket.ErrTicketTypeNotFound {
			response.NotFound(c, "Ticket type not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := ticketdto.TicketTypeResponse{
		ID:      updatedTicket.ID,
		EventID: updatedTicket.EventID,
		Name:    updatedTicket.Name, Description: updatedTicket.Description,
		Price:            updatedTicket.Price,
		QuantityTotal:    updatedTicket.QuantityTotal,
		QuantitySold:     updatedTicket.QuantitySold,
		QuantityReserved: updatedTicket.QuantityReserved,
		MaxPerOrder:      updatedTicket.MaxPerOrder,
		SalesStartsAt:    updatedTicket.SalesStartsAt,
		SalesEndsAt:      updatedTicket.SalesEndsAt,
		IsActive:         updatedTicket.IsActive}

	response.OK(c, "Operation successful", res)
}

// Delete godoc
// @Summary      Delete ticket type
// @Description  Deletes a ticket type. Must be event organizer. Cannot delete if bookings exist.
// @Tags         Ticket Types
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Ticket Type ID"
// @Success      204 "Ticket type deleted successfully"
// @Failure      400 {object} response.ErrorResponse "Ticket type ID required or cannot delete with existing bookings"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only event organizer can delete"
// @Failure      404 {object} response.ErrorResponse "Ticket type, event, or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /tickets/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	ticketTypeID := c.Param("id")
	if ticketTypeID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Ticket type ID required")
		return
	}

	err := h.delete.Execute(c.Request.Context(), userID, ticketTypeID)
	if err != nil {
		if err == ticket.ErrUnauthorized {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == ticket.ErrTicketTypeNotFound {
			response.NotFound(c, "Ticket type not found")
			return
		}
		if err == ticket.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == ticket.ErrCannotDeleteTicketType {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cannot delete ticket type with existing sales")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.NoContent(c)
}
