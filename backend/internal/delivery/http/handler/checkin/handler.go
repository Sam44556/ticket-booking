package checkin

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/checkin"
	checkindto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/checkin"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	scanTicket   *checkin.ScanTicketUseCase
	getCheckIn   *checkin.GetCheckInUseCase
	listCheckIns *checkin.ListCheckInsUseCase
}

func NewHandler(
	scanTicket *checkin.ScanTicketUseCase,
	getCheckIn *checkin.GetCheckInUseCase,
	listCheckIns *checkin.ListCheckInsUseCase,
) *Handler {
	return &Handler{
		scanTicket:   scanTicket,
		getCheckIn:   getCheckIn,
		listCheckIns: listCheckIns,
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
		if err == checkin.ErrTicketNotValid {
			response.Fail(c, http.StatusBadRequest, "TICKET_INVALID", "Ticket is not valid")
			return
		}
		if err == checkin.ErrTicketNotFound {
			response.NotFound(c, "Ticket not found")
			return
		}
		if err == checkin.ErrStaffNotFound {
			response.NotFound(c, "Scanner assignment not found")
			return
		}
		if err == checkin.ErrUnauthorized {
			response.Forbidden(c, "Scanner permission required")
			return
		}
		if err == checkin.ErrTicketAlreadyUsed {
			response.Fail(c, http.StatusConflict, "TICKET_USED", "Ticket already checked in")
			return
		}
		if err == checkin.ErrCheckInFailed {
			response.Fail(c, http.StatusBadRequest, "CHECKIN_FAILED", "Check-in failed")
			return
		}
		response.InternalServerError(c)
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
		if err == checkin.ErrCheckInNotFound {
			response.NotFound(c, "Check-in not found")
			return
		}
		if err == checkin.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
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
		if err == checkin.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	var items []checkindto.CheckInResponse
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
