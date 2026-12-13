package event

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/event"
	eventdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/event"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	create  *event.CreateUseCase
	get     *event.GetUseCase
	list    *event.ListUseCase
	update  *event.UpdateUseCase
	publish *event.PublishUseCase
	cancel  *event.CancelUseCase
	delete  *event.DeleteUseCase
}

func NewHandler(
	create *event.CreateUseCase,
	get *event.GetUseCase,
	list *event.ListUseCase,
	update *event.UpdateUseCase,
	publish *event.PublishUseCase,
	cancel *event.CancelUseCase,
	delete *event.DeleteUseCase,
) *Handler {
	return &Handler{
		create:  create,
		get:     get,
		list:    list,
		update:  update,
		publish: publish,
		cancel:  cancel,
		delete:  delete,
	}
}

// Create godoc
// @Summary      Create a new event
// @Description  Creates a new event. Requires approved organizer account.
// @Tags         Events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body eventdto.CreateEventRequest true "Event details"
// @Success      201 {object} response.SuccessResponse{data=eventdto.EventResponse} "Event created successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Organizer approval required"
// @Failure      404 {object} response.ErrorResponse "Organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events [post]
func (h *Handler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req eventdto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := event.CreateInput{
		UserID:       userID,
		Title:        req.Title,
		Description:  req.Description,
		Category:     req.Category,
		VenueName:    req.VenueName,
		VenueAddress: req.VenueAddress,
		StartsAt:     req.StartsAt,
		EndsAt:       req.EndsAt,
		EventImage:   req.EventImage,
	}

	newEvent, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := eventdto.EventResponse{
		ID:           newEvent.ID,
		OrganizerID:  newEvent.OrganizerID,
		Title:        newEvent.Title,
		Description:  newEvent.Description,
		Category:     string(newEvent.Category),
		VenueName:    newEvent.VenueName,
		VenueAddress: newEvent.VenueAddress,
		StartsAt:     newEvent.StartsAt,
		EndsAt:       newEvent.EndsAt,
		EventImage:   newEvent.EventImage,
		Status:       string(newEvent.Status),
		CreatedAt:    newEvent.CreatedAt,
		UpdatedAt:    newEvent.UpdatedAt,
	}

	response.Created(c, "Event created successfully", res)
}

// Get godoc
// @Summary      Get event by ID
// @Description  Returns detailed information about a specific event
// @Tags         Events
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Event ID"
// @Success      200 {object} response.SuccessResponse{data=eventdto.EventResponse} "Event retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Event ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied"
// @Failure      404 {object} response.ErrorResponse "Event or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Event ID required")
		return
	}

	evt, err := h.get.Execute(c.Request.Context(), userID, eventID)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == event.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := mapEventToResponse(evt)
	response.OK(c, "Event retrieved successfully", res)
}

// List godoc
// @Summary      List events
// @Description  Returns all events for the authenticated organizer
// @Tags         Events
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=[]eventdto.EventResponse} "Events retrieved successfully"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Organizer approval required"
// @Failure      404 {object} response.ErrorResponse "Organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events [get]
func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	events, err := h.list.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		response.InternalServerError(c)
		return
	}

	var items []eventdto.EventResponse
	for _, evt := range events {
		items = append(items, mapEventToResponse(evt))
	}

	response.OK(c, "Events retrieved successfully", items)
}

// Update godoc
// @Summary      Update event
// @Description  Updates event details. Must be event organizer.
// @Tags         Events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Event ID"
// @Param        request body eventdto.UpdateEventRequest true "Updated event details"
// @Success      200 {object} response.SuccessResponse{data=eventdto.EventResponse} "Event updated successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or event ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied or organizer approval required"
// @Failure      404 {object} response.ErrorResponse "Event or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Event ID required")
		return
	}

	var req eventdto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := event.UpdateInput{
		UserID:       userID,
		EventID:      eventID,
		Title:        req.Title,
		Description:  req.Description,
		Category:     req.Category,
		VenueName:    req.VenueName,
		VenueAddress: req.VenueAddress,
		StartsAt:     req.StartsAt,
		EndsAt:       req.EndsAt,
		EventImage:   req.EventImage,
	}

	updatedEvent, err := h.update.Execute(c.Request.Context(), input)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == event.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := mapEventToResponse(updatedEvent)
	response.OK(c, "Event updated successfully", res)
}

// Publish godoc
// @Summary      Publish event
// @Description  Changes event status from draft to published. Must be event organizer.
// @Tags         Events
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Event ID"
// @Success      200 {object} response.SuccessResponse{data=eventdto.EventResponse} "Event published successfully"
// @Failure      400 {object} response.ErrorResponse "Event ID required or cannot publish in current status"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied or organizer approval required"
// @Failure      404 {object} response.ErrorResponse "Event or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events/{id}/publish [post]
func (h *Handler) Publish(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Event ID required")
		return
	}

	publishedEvent, err := h.publish.Execute(c.Request.Context(), userID, eventID)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == event.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == eventdomain.ErrInvalidStatus {
			response.Fail(c, http.StatusBadRequest, "INVALID_STATUS", "Event cannot be published in current status")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := mapEventToResponse(publishedEvent)
	response.OK(c, "Event published successfully", res)
}

// Cancel godoc
// @Summary      Cancel event
// @Description  Cancels a published event. Must be event organizer.
// @Tags         Events
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Event ID"
// @Success      200 {object} response.SuccessResponse{data=eventdto.EventResponse} "Event cancelled successfully"
// @Failure      400 {object} response.ErrorResponse "Event ID required or cannot cancel in current status"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied or organizer approval required"
// @Failure      404 {object} response.ErrorResponse "Event or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events/{id}/cancel [post]
func (h *Handler) Cancel(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Event ID required")
		return
	}

	cancelledEvent, err := h.cancel.Execute(c.Request.Context(), userID, eventID)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == event.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == eventdomain.ErrInvalidStatus {
			response.Fail(c, http.StatusBadRequest, "INVALID_STATUS", "Event cannot be cancelled in current status")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := mapEventToResponse(cancelledEvent)
	response.OK(c, "Event cancelled successfully", res)
}

// Delete godoc
// @Summary      Delete event
// @Description  Deletes a draft event. Must be event organizer. Cannot delete published events.
// @Tags         Events
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Event ID"
// @Success      204 "Event deleted successfully"
// @Failure      400 {object} response.ErrorResponse "Event ID required or cannot delete published event"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Access denied or organizer approval required"
// @Failure      404 {object} response.ErrorResponse "Event or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /events/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Event ID required")
		return
	}

	err := h.delete.Execute(c.Request.Context(), userID, eventID)
	if err != nil {
		if err == event.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == event.ErrEventNotFound {
			response.NotFound(c, "Event not found")
			return
		}
		if err == event.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == event.ErrCannotDeletePublishedEvent {
			response.Fail(c, http.StatusBadRequest, "CANNOT_DELETE", "Cannot delete published event")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.NoContent(c)
}

func mapEventToResponse(evt *eventdomain.Event) eventdto.EventResponse {
	return eventdto.EventResponse{
		ID:           evt.ID,
		OrganizerID:  evt.OrganizerID,
		Title:        evt.Title,
		Description:  evt.Description,
		Category:     string(evt.Category),
		VenueName:    evt.VenueName,
		VenueAddress: evt.VenueAddress,
		StartsAt:     evt.StartsAt,
		EndsAt:       evt.EndsAt,
		EventImage:   evt.EventImage,
		Status:       string(evt.Status),
		CreatedAt:    evt.CreatedAt,
		UpdatedAt:    evt.UpdatedAt,
	}
}
