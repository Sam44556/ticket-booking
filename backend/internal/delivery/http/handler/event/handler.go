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

// Create handles POST /events
func (h *Handler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req eventdto.CreateRequest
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
		response.InternalServerError(c, err)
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

	response.Created(c, res)
}

// Get handles GET /events/:id
func (h *Handler) Get(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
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
		if err == event.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := eventdto.EventResponse{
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

	response.OK(c, res)
}

// List handles GET /events
func (h *Handler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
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
		response.InternalServerError(c, err)
		return
	}

	var items []eventdto.EventResponse
	for _, evt := range events {
		items = append(items, eventdto.EventResponse{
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
		})
	}

	response.OK(c, items)
}

// Update handles PUT /events/:id
func (h *Handler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
		return
	}

	var req eventdto.UpdateRequest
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
		if err == event.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := eventdto.EventResponse{
		ID:           updatedEvent.ID,
		OrganizerID:  updatedEvent.OrganizerID,
		Title:        updatedEvent.Title,
		Description:  updatedEvent.Description,
		Category:     string(updatedEvent.Category),
		VenueName:    updatedEvent.VenueName,
		VenueAddress: updatedEvent.VenueAddress,
		StartsAt:     updatedEvent.StartsAt,
		EndsAt:       updatedEvent.EndsAt,
		EventImage:   updatedEvent.EventImage,
		Status:       string(updatedEvent.Status),
		CreatedAt:    updatedEvent.CreatedAt,
		UpdatedAt:    updatedEvent.UpdatedAt,
	}

	response.OK(c, res)
}

// Publish handles POST /events/:id/publish
func (h *Handler) Publish(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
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
		if err == event.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == eventdomain.ErrInvalidStatus {
			response.Fail(c, http.StatusBadRequest, "Event cannot be published in current status", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := eventdto.EventResponse{
		ID:           publishedEvent.ID,
		OrganizerID:  publishedEvent.OrganizerID,
		Title:        publishedEvent.Title,
		Description:  publishedEvent.Description,
		Category:     string(publishedEvent.Category),
		VenueName:    publishedEvent.VenueName,
		VenueAddress: publishedEvent.VenueAddress,
		StartsAt:     publishedEvent.StartsAt,
		EndsAt:       publishedEvent.EndsAt,
		EventImage:   publishedEvent.EventImage,
		Status:       string(publishedEvent.Status),
		CreatedAt:    publishedEvent.CreatedAt,
		UpdatedAt:    publishedEvent.UpdatedAt,
	}

	response.OK(c, res)
}

// Cancel handles POST /events/:id/cancel
func (h *Handler) Cancel(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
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
		if err == event.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == eventdomain.ErrInvalidStatus {
			response.Fail(c, http.StatusBadRequest, "Event cannot be cancelled in current status", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := eventdto.EventResponse{
		ID:           cancelledEvent.ID,
		OrganizerID:  cancelledEvent.OrganizerID,
		Title:        cancelledEvent.Title,
		Description:  cancelledEvent.Description,
		Category:     string(cancelledEvent.Category),
		VenueName:    cancelledEvent.VenueName,
		VenueAddress: cancelledEvent.VenueAddress,
		StartsAt:     cancelledEvent.StartsAt,
		EndsAt:       cancelledEvent.EndsAt,
		EventImage:   cancelledEvent.EventImage,
		Status:       string(cancelledEvent.Status),
		CreatedAt:    cancelledEvent.CreatedAt,
		UpdatedAt:    cancelledEvent.UpdatedAt,
	}

	response.OK(c, res)
}

// Delete handles DELETE /events/:id
func (h *Handler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	eventID := c.Param("id")
	if eventID == "" {
		response.Fail(c, http.StatusBadRequest, "Event ID required", nil)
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
		if err == event.ErrAccessDenied {
			response.Forbidden(c, "Access denied")
			return
		}
		if err == event.ErrCannotDeletePublishedEvent {
			response.Fail(c, http.StatusBadRequest, "Cannot delete published event", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.NoContent(c)
}
