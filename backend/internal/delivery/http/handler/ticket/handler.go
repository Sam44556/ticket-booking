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
	create *ticket.CreateUseCase
	get    *ticket.GetUseCase
	list   *ticket.ListUseCase
	update *ticket.UpdateUseCase
	delete *ticket.DeleteUseCase
}

func NewHandler(
	create *ticket.CreateUseCase,
	get *ticket.GetUseCase,
	list *ticket.ListUseCase,
	update *ticket.UpdateUseCase,
	delete *ticket.DeleteUseCase,
) *Handler {
	return &Handler{
		create: create,
		get:    get,
		list:   list,
		update: update,
		delete: delete,
	}
}

// Create handles POST /events/:eventId/tickets
func (h *Handler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("eventId")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
		return
	}

	var req ticketdto.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := ticket.CreateInput{
		UserID:        userID,
		EventID:       eventID,
		Name:          req.Name,
		Type:          req.Type,
		Description:   req.Description,
		Price:         req.Price,
		QuantityTotal: req.QuantityTotal,
		MaxPerOrder:   req.MaxPerOrder,
		SalesStartsAt: req.SalesStartsAt,
		SalesEndsAt:   req.SalesEndsAt,
	}

	newTicket, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		if err == ticket.ErrOrganizerNotFound {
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
		if err == ticket.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := ticketdto.TicketTypeResponse{
		ID:               newTicket.ID,
		EventID:          newTicket.EventID,
		Name:             newTicket.Name,
		Type:             string(newTicket.Type),
		Description:      newTicket.Description,
		Price:            newTicket.Price,
		QuantityTotal:    newTicket.QuantityTotal,
		QuantitySold:     newTicket.QuantitySold,
		QuantityReserved: newTicket.QuantityReserved,
		MaxPerOrder:      newTicket.MaxPerOrder,
		SalesStartsAt:    newTicket.SalesStartsAt,
		SalesEndsAt:      newTicket.SalesEndsAt,
		IsActive:         newTicket.IsActive,
		CreatedAt:        newTicket.CreatedAt,
		UpdatedAt:        newTicket.UpdatedAt,
	}

	response.Created(c, res)
}

// Get handles GET /tickets/:id
func (h *Handler) Get(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	ticketTypeID := c.Param("id")
	if ticketTypeID == "" {
		response.Fail(c, http.StatusBadRequest, "Ticket type ID required", nil)
		return
	}

	ticketType, err := h.get.Execute(c.Request.Context(), userID, ticketTypeID)
	if err != nil {
		if err == ticket.ErrOrganizerNotFound {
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
		if err == ticket.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := ticketdto.TicketTypeResponse{
		ID:               ticketType.ID,
		EventID:          ticketType.EventID,
		Name:             ticketType.Name,
		Type:             string(ticketType.Type),
		Description:      ticketType.Description,
		Price:            ticketType.Price,
		QuantityTotal:    ticketType.QuantityTotal,
		QuantitySold:     ticketType.QuantitySold,
		QuantityReserved: ticketType.QuantityReserved,
		MaxPerOrder:      ticketType.MaxPerOrder,
		SalesStartsAt:    ticketType.SalesStartsAt,
		SalesEndsAt:      ticketType.SalesEndsAt,
		IsActive:         ticketType.IsActive,
		CreatedAt:        ticketType.CreatedAt,
		UpdatedAt:        ticketType.UpdatedAt,
	}

	response.OK(c, res)
}

// List handles GET /events/:eventId/tickets
func (h *Handler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("eventId")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
		return
	}

	tickets, err := h.list.Execute(c.Request.Context(), userID, eventID)
	if err != nil {
		if err == ticket.ErrOrganizerNotFound {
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
		if err == ticket.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	var items []ticketdto.TicketTypeResponse
	for _, t := range tickets {
		items = append(items, ticketdto.TicketTypeResponse{
			ID:               t.ID,
			EventID:          t.EventID,
			Name:             t.Name,
			Type:             string(t.Type),
			Description:      t.Description,
			Price:            t.Price,
			QuantityTotal:    t.QuantityTotal,
			QuantitySold:     t.QuantitySold,
			QuantityReserved: t.QuantityReserved,
			MaxPerOrder:      t.MaxPerOrder,
			SalesStartsAt:    t.SalesStartsAt,
			SalesEndsAt:      t.SalesEndsAt,
			IsActive:         t.IsActive,
			CreatedAt:        t.CreatedAt,
			UpdatedAt:        t.UpdatedAt,
		})
	}

	response.OK(c, items)
}

// Update handles PUT /tickets/:id
func (h *Handler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	ticketTypeID := c.Param("id")
	if ticketTypeID == "" {
		response.Fail(c, http.StatusBadRequest, "Ticket type ID required", nil)
		return
	}

	var req ticketdto.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := ticket.UpdateInput{
		UserID:        userID,
		TicketTypeID:  ticketTypeID,
		Name:          req.Name,
		Type:          req.Type,
		Description:   req.Description,
		Price:         req.Price,
		QuantityTotal: req.QuantityTotal,
		MaxPerOrder:   req.MaxPerOrder,
		SalesStartsAt: req.SalesStartsAt,
		SalesEndsAt:   req.SalesEndsAt,
		IsActive:      req.IsActive,
	}

	updatedTicket, err := h.update.Execute(c.Request.Context(), input)
	if err != nil {
		if err == ticket.ErrOrganizerNotFound {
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
		if err == ticket.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := ticketdto.TicketTypeResponse{
		ID:               updatedTicket.ID,
		EventID:          updatedTicket.EventID,
		Name:             updatedTicket.Name,
		Type:             string(updatedTicket.Type),
		Description:      updatedTicket.Description,
		Price:            updatedTicket.Price,
		QuantityTotal:    updatedTicket.QuantityTotal,
		QuantitySold:     updatedTicket.QuantitySold,
		QuantityReserved: updatedTicket.QuantityReserved,
		MaxPerOrder:      updatedTicket.MaxPerOrder,
		SalesStartsAt:    updatedTicket.SalesStartsAt,
		SalesEndsAt:      updatedTicket.SalesEndsAt,
		IsActive:         updatedTicket.IsActive,
		CreatedAt:        updatedTicket.CreatedAt,
		UpdatedAt:        updatedTicket.UpdatedAt,
	}

	response.OK(c, res)
}

// Delete handles DELETE /tickets/:id
func (h *Handler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	ticketTypeID := c.Param("id")
	if ticketTypeID == "" {
		response.Fail(c, http.StatusBadRequest, "Ticket type ID required", nil)
		return
	}

	err := h.delete.Execute(c.Request.Context(), userID, ticketTypeID)
	if err != nil {
		if err == ticket.ErrOrganizerNotFound {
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
		if err == ticket.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == ticket.ErrCannotDeleteTicketType {
			response.Fail(c, http.StatusBadRequest, "Cannot delete ticket type with existing sales", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.NoContent(c)
}
