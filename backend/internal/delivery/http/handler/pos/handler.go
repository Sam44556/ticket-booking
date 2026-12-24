package pos

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/pos"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	posdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/pos"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	assignStaff      *pos.AssignStaffUseCase
	listStaff        *pos.ListStaffUseCase
	updateStaffRole  *pos.UpdateStaffRoleUseCase
	removeStaff      *pos.RemoveStaffUseCase
	sellTickets      *pos.SellTicketsUseCase
}

func NewHandler(
	assignStaff *pos.AssignStaffUseCase,
	listStaff *pos.ListStaffUseCase,
	updateStaffRole *pos.UpdateStaffRoleUseCase,
	removeStaff *pos.RemoveStaffUseCase,
	sellTickets *pos.SellTicketsUseCase,
) *Handler {
	return &Handler{
		assignStaff:     assignStaff,
		listStaff:       listStaff,
		updateStaffRole: updateStaffRole,
		removeStaff:     removeStaff,
		sellTickets:     sellTickets,
	}
}

// AssignStaff godoc
// @Summary      Assign POS staff
// @Description  Assigns a staff member to an organizer's POS system
// @Tags         POS
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body posdto.AssignStaffRequest true "Staff assignment details"
// @Success      201 {object} response.SuccessResponse{data=posdto.StaffResponse} "Staff assigned successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only organizer can assign staff"
// @Failure      404 {object} response.ErrorResponse "User or organizer not found"
// @Failure      409 {object} response.ErrorResponse "Staff already assigned"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /pos/staff [post]
func (h *Handler) AssignStaff(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req posdto.AssignStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := pos.AssignStaffInput{
		OrganizerUserID: userID,
		StaffUserID:     req.UserID,
		Role:            posdomain.StaffRole(req.Role),
	}

	err := h.assignStaff.Execute(c.Request.Context(), input)
	if err != nil {
		if err == pos.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == pos.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == pos.ErrUserNotFound {
			response.NotFound(c, "Staff user not found")
			return
		}
		if err == pos.ErrInvalidStaffRole {
			response.ValidationFail(c, "Invalid staff role")
			return
		}
		if err == pos.ErrStaffAlreadyExists {
			response.Fail(c, http.StatusConflict, "ERROR", "Staff already assigned")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.Created(c, "Staff assigned successfully", gin.H{})
}

// ListStaff godoc
// @Summary      List POS staff
// @Description  Returns all staff members assigned to the organizer
// @Tags         POS
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=[]posdto.StaffResponse} "Staff list retrieved successfully"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Organizer access required"
// @Failure      404 {object} response.ErrorResponse "Organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /pos/staff [get]
func (h *Handler) ListStaff(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	staff, err := h.listStaff.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == pos.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == pos.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		response.InternalServerError(c)
		return
	}

	var items []posdto.StaffResponse
	for _, s := range staff {
		items = append(items, posdto.StaffResponse{
			ID:          s.ID,
			OrganizerID: s.OrganizerID,
			UserID:      s.UserID,
			AssignedBy:  s.AssignedBy,
			Role:        string(s.StaffRole),
			CreatedAt:   s.CreatedAt,
		})
	}

	response.OK(c, "Operation successful", items)
}

// UpdateStaffRole godoc
// @Summary      Update staff role
// @Description  Updates a staff member's role (cashier or scanner)
// @Tags         POS
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Staff ID"
// @Param        request body posdto.UpdateStaffRoleRequest true "New role"
// @Success      200 {object} response.SuccessResponse{data=posdto.StaffResponse} "Staff role updated successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or staff ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only organizer can update staff"
// @Failure      404 {object} response.ErrorResponse "Staff or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /pos/staff/{id}/role [put]
func (h *Handler) UpdateStaffRole(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	staffUserID := c.Param("id")
	if staffUserID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Staff user ID required")
		return
	}

	var req posdto.UpdateStaffRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := pos.UpdateStaffRoleInput{
		OrganizerUserID: userID,
		StaffUserID:     staffUserID,
		NewRole:         posdomain.StaffRole(req.Role),
	}

	err := h.updateStaffRole.Execute(c.Request.Context(), input)
	if err != nil {
		if err == pos.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == pos.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == pos.ErrStaffNotFound {
			response.NotFound(c, "Staff not found")
			return
		}
		if err == pos.ErrInvalidStaffRole {
			response.ValidationFail(c, "Invalid staff role")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Staff role updated successfully", gin.H{})
}

// RemoveStaff godoc
// @Summary      Remove POS staff
// @Description  Removes a staff member from the organizer's POS system
// @Tags         POS
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Staff ID"
// @Success      204 "Staff removed successfully"
// @Failure      400 {object} response.ErrorResponse "Staff ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only organizer can remove staff"
// @Failure      404 {object} response.ErrorResponse "Staff or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /pos/staff/{id} [delete]
func (h *Handler) RemoveStaff(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	staffUserID := c.Param("id")
	if staffUserID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Staff user ID required")
		return
	}

	input := pos.RemoveStaffInput{
		OrganizerUserID: userID,
		StaffUserID:     staffUserID,
	}

	err := h.removeStaff.Execute(c.Request.Context(), input)
	if err != nil {
		if err == pos.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == pos.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		if err == pos.ErrStaffNotFound {
			response.NotFound(c, "Staff not found")
			return
		}
		if err == pos.ErrCannotRemoveSelf {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cannot remove self")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.NoContent(c)
}

// SellTickets godoc
// @Summary      Sell tickets at POS (Cash)
// @Description  Creates booking, processes cash payment, and issues tickets instantly
// @Tags         POS
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body posdto.CashSaleRequest true "Ticket sale details"
// @Success      201 {object} response.SuccessResponse{data=posdto.CashSaleResponse} "Tickets sold successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or insufficient tickets"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Only POS staff can sell tickets"
// @Failure      404 {object} response.ErrorResponse "Event, ticket type, or staff not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /pos/sales [post]
func (h *Handler) SellTickets(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req posdto.CashSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	var items []pos.CashSaleItem
	for _, item := range req.Items {
		items = append(items, pos.CashSaleItem{
			TicketTypeID: item.TicketTypeID,
			Quantity:     item.Quantity,
		})
	}

	input := pos.SellTicketsInput{
		SoldByUserID: userID,
		EventID:      req.EventID,
		BuyerName:    req.BuyerName,
		BuyerEmail:   req.BuyerEmail,
		BuyerPhone:   req.BuyerPhone,
		Items:        items,
	}

	result, err := h.sellTickets.Execute(c.Request.Context(), input)
	if err != nil {
		if err == pos.ErrInvalidSale {
			response.ValidationFail(c, "Invalid sale data")
			return
		}
		if err == pos.ErrUserNotFound {
			response.NotFound(c, "User not found")
			return
		}
		if err == pos.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer not found")
			return
		}
		if err == pos.ErrStaffNotFound {
			response.NotFound(c, "Staff assignment not found")
			return
		}
		if err == pos.ErrUnauthorized {
			response.Forbidden(c, "POS operator permission required")
			return
		}
		if err == pos.ErrCashSaleFailed {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Cash sale failed")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := posdto.CashSaleResponse{
		BookingReference: result.Booking.BookingReference,
		PaymentReference: result.Payment.ID,
		TotalAmount:      result.Payment.Amount,	}

	response.Created(c, "Operation successful", res)
}


