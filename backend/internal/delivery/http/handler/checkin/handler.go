package checkin

import (
	"errors"
	"log"
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/checkin"
	checkindto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/checkin"
	eventdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/event"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	scanTicket   *checkin.ScanTicketUseCase
	getCheckIn   *checkin.GetCheckInUseCase
	listCheckIns *checkin.ListCheckInsUseCase
	listEvents   *checkin.ListScannerEventsUseCase
}

func NewHandler(
	scanTicket *checkin.ScanTicketUseCase,
	getCheckIn *checkin.GetCheckInUseCase,
	listCheckIns *checkin.ListCheckInsUseCase,
	listEvents *checkin.ListScannerEventsUseCase,
) *Handler {
	return &Handler{
		scanTicket:   scanTicket,
		getCheckIn:   getCheckIn,
		listCheckIns: listCheckIns,
		listEvents:   listEvents,
	}
}

// ScanTicket godoc
// @Summary      Scan and check-in ticket
// @Description  Scans a ticket code and marks it as used
// @Tags         Check-in
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body checkindto.ScanTicketRequest true "Ticket scan details"
// @Success      200 {object} response.SuccessResponse{data=checkindto.CheckInResponse} "Ticket checked in successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or ticket already used"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only scanner staff can check-in tickets"
// @Failure      404 {object} response.ErrorResponse "Ticket or staff not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /checkins/scan [post]
func (h *Handler) ScanTicket(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req checkindto.ScanTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := checkin.ScanTicketInput{
		QRCode:        req.QRCode,
		ScannerUserID: userID,
		Notes:         req.Notes,
	}

	checkIn, err := h.scanTicket.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, checkin.ErrTicketAlreadyUsed):
			response.Fail(c, http.StatusConflict, "TICKET_USED", "Ticket already checked in")
		case errors.Is(err, checkin.ErrTicketNotValid):
			response.Fail(c, http.StatusBadRequest, "TICKET_INVALID", "Ticket is not valid")
		case errors.Is(err, checkin.ErrTicketNotFound):
			response.NotFound(c, "Ticket not found")
		case errors.Is(err, checkin.ErrStaffNotFound):
			response.NotFound(c, "Scanner assignment not found")
		case errors.Is(err, checkin.ErrUnauthorized):
			response.Forbidden(c, "Scanner permission required")
		case errors.Is(err, checkin.ErrCheckInFailed):
			response.Fail(c, http.StatusBadRequest, "CHECKIN_FAILED", "Check-in failed")
		default:
			log.Printf("checkin handler scan error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := checkindto.CheckInResponse{
		ID:            checkIn.ID,
		TicketID:      checkIn.TicketID,
		ScannerUserID: checkIn.ScannerUserID,
		CheckedInAt:   checkIn.CheckedInAt,
		Notes:         checkIn.Notes,
	}

	response.Created(c, "Ticket checked in successfully", res)
}

// GetCheckIn godoc
// @Summary      Get check-in details
// @Description  Returns check-in information for a specific ticket
// @Tags         Check-in
// @Produce      json
// @Security     BearerAuth
// @Param        ticketId path string true "Ticket ID"
// @Success      200 {object} response.SuccessResponse{data=checkindto.CheckInResponse} "Check-in retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Ticket ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      404 {object} response.ErrorResponse "Check-in not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /checkins/{ticketId} [get]
func (h *Handler) GetCheckIn(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	ticketID := c.Param("ticketId")
	if ticketID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_ID", "Ticket ID required")
		return
	}

	checkIn, err := h.getCheckIn.Execute(c.Request.Context(), ticketID, userID)
	if err != nil {
		switch {
		case errors.Is(err, checkin.ErrCheckInNotFound):
			response.NotFound(c, "Check-in not found")
		case errors.Is(err, checkin.ErrUnauthorized):
			response.Forbidden(c, "Access denied")
		default:
			log.Printf("checkin handler get error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := checkindto.CheckInResponse{
		ID:            checkIn.ID,
		TicketID:      checkIn.TicketID,
		ScannerUserID: checkIn.ScannerUserID,
		CheckedInAt:   checkIn.CheckedInAt,
		Notes:         checkIn.Notes,
	}

	response.OK(c, "Check-in retrieved successfully", res)
}

// ListCheckIns godoc
// @Summary      List check-ins for event
// @Description  Returns all check-ins for a specific event
// @Tags         Check-in
// @Produce      json
// @Security     BearerAuth
// @Param        event_id query string true "Event ID"
// @Success      200 {object} response.SuccessResponse{data=[]checkindto.CheckInResponse} "Check-ins retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Event ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /checkins [get]
func (h *Handler) ListCheckIns(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	checkIns, err := h.listCheckIns.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, checkin.ErrUnauthorized) {
			response.Forbidden(c, "Access denied")
			return
		}
		log.Printf("checkin handler list error: %v", err)
		response.InternalServerError(c)
		return
	}

	items := make([]checkindto.CheckInResponse, 0, len(checkIns))
	for _, ci := range checkIns {
		items = append(items, checkindto.CheckInResponse{
			ID:            ci.ID,
			TicketID:      ci.TicketID,
			ScannerUserID: ci.ScannerUserID,
			CheckedInAt:   ci.CheckedInAt,
			Notes:         ci.Notes,
		})
	}

	response.OK(c, "Check-ins retrieved successfully", items)
}

func (h *Handler) ListEvents(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	events, err := h.listEvents.Execute(c.Request.Context(), userID)
	if err != nil {
		log.Printf("checkin handler list events error: %v", err)
		response.InternalServerError(c)
		return
	}

	items := make([]eventdto.EventResponse, 0, len(events))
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

	response.OK(c, "Scanner events retrieved successfully", items)
}
