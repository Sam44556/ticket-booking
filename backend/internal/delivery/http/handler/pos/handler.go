package pos

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/pos"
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

// AssignStaff handles POST /pos/staff
func (h *Handler) AssignStaff(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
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
		StaffUserID:     req.StaffUserID,
		Role:            req.Role,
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
			response.Fail(c, http.StatusConflict, "Staff already assigned", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.Created(c, gin.H{"message": "Staff assigned successfully"})
}

// ListStaff handles GET /pos/staff
func (h *Handler) ListStaff(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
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
		response.InternalServerError(c, err)
		return
	}

	var items []posdto.StaffResponse
	for _, s := range staff {
		items = append(items, posdto.StaffResponse{
			ID:          s.ID,
			OrganizerID: s.OrganizerID,
			UserID:      s.UserID,
			AssignedBy:  s.AssignedBy,
			StaffRole:   string(s.StaffRole),
			AssignedAt:  s.AssignedAt,
		})
	}

	response.OK(c, items)
}

// UpdateStaffRole handles PUT /pos/staff/:id/role
func (h *Handler) UpdateStaffRole(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	staffUserID := c.Param("id")
	if staffUserID == "" {
		response.Fail(c, http.StatusBadRequest, "Staff user ID required", nil)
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
		NewRole:         req.NewRole,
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
		response.InternalServerError(c, err)
		return
	}

	response.OK(c, gin.H{"message": "Staff role updated successfully"})
}

// RemoveStaff handles DELETE /pos/staff/:id
func (h *Handler) RemoveStaff(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	staffUserID := c.Param("id")
	if staffUserID == "" {
		response.Fail(c, http.StatusBadRequest, "Staff user ID required", nil)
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
			response.Fail(c, http.StatusBadRequest, "Cannot remove self", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	response.NoContent(c)
}

// SellTickets handles POST /pos/sales
func (h *Handler) SellTickets(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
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
			response.Fail(c, http.StatusBadRequest, "Cash sale failed", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := posdto.CashSaleResponse{
		BookingReference: result.Booking.BookingReference,
		PaymentReference: result.Payment.ID,
		TotalAmount:      result.Payment.Amount,
		Status:           string(result.Payment.Status),
	}

	response.Created(c, res)
}
