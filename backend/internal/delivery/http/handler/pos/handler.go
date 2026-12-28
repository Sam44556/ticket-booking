package pos

import (
	"log"
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/pos"
	eventdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/event"
	posdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/pos"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	assignStaff     *pos.AssignStaffUseCase
	listStaff       *pos.ListStaffUseCase
	updateStaffRole *pos.UpdateStaffRoleUseCase
	removeStaff     *pos.RemoveStaffUseCase
	sellTickets     *pos.SellTicketsUseCase
	listEvents      *pos.ListOperatorEventsUseCase
	listSales       *pos.ListOperatorSalesUseCase
}

func NewHandler(
	assignStaff *pos.AssignStaffUseCase,
	listStaff *pos.ListStaffUseCase,
	updateStaffRole *pos.UpdateStaffRoleUseCase,
	removeStaff *pos.RemoveStaffUseCase,
	sellTickets *pos.SellTicketsUseCase,
	listEvents *pos.ListOperatorEventsUseCase,
	listSales *pos.ListOperatorSalesUseCase,
) *Handler {
	return &Handler{
		assignStaff:     assignStaff,
		listStaff:       listStaff,
		updateStaffRole: updateStaffRole,
		removeStaff:     removeStaff,
		sellTickets:     sellTickets,
		listEvents:      listEvents,
		listSales:       listSales,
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
func toStaffResponse(detail *pos.StaffMemberDetails) posdto.StaffResponse {
	return posdto.StaffResponse{
		ID:          detail.Staff.ID,
		OrganizerID: detail.Staff.OrganizerID,
		UserID:      detail.Staff.UserID,
		FullName:    detail.FullName,
		Email:       detail.Email,
		Phone:       detail.Phone,
		AssignedBy:  detail.Staff.AssignedBy,
		Role:        string(detail.Staff.StaffRole),
		CreatedAt:   detail.Staff.CreatedAt,
	}
}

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
		FullName:        req.FullName,
		Email:           req.Email,
		Phone:           req.Phone,
		Password:        req.Password,
		Role:            posdomain.StaffRole(req.Role),
	}

	created, err := h.assignStaff.Execute(c.Request.Context(), input)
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
		if err == pos.ErrInvalidStaffRole || err == pos.ErrInvalidStaffInput {
			response.ValidationFail(c, "Provide a valid full name, email, password (min 8 chars), and staff role")
			return
		}
		if err == pos.ErrEmailAlreadyExists {
			response.Fail(c, http.StatusConflict, "USER_EXISTS", "A user with this email already exists")
			return
		}
		if err == pos.ErrStaffAlreadyExists {
			response.Fail(c, http.StatusConflict, "ERROR", "Staff already assigned")
			return
		}
		response.InternalServerError(c)
		return
	}

	response.Created(c, "Staff assigned successfully", toStaffResponse(created))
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

	items := make([]posdto.StaffResponse, 0, len(staff))
	for _, s := range staff {
		items = append(items, toStaffResponse(s))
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
		SoldByUserID:  userID,
		EventID:       req.EventID,
		BuyerName:     req.BuyerName,
		BuyerEmail:    req.BuyerEmail,
		BuyerPhone:    req.BuyerPhone,
		PaymentMethod: req.PaymentMethod,
		Items:         items,
	}

	result, err := h.sellTickets.Execute(c.Request.Context(), input)
	if err != nil {
		if err == pos.ErrInvalidSale {
			response.ValidationFail(c, "Invalid sale data or event is not open for ticket sales")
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
			response.Fail(c, http.StatusBadRequest, "SALE_FAILED", "Sale could not be completed. Check ticket availability.")
			return
		}
		log.Printf("pos handler sell error: %v", err)
		response.InternalServerError(c)
		return
	}

	tickets := result.Tickets
	if tickets == nil {
		tickets = make([]string, 0)
	}
	issued := make([]posdto.IssuedTicketResponse, 0, len(result.IssuedTickets))
	for _, item := range result.IssuedTickets {
		issued = append(issued, posdto.IssuedTicketResponse{
			ID:         item.ID,
			TicketCode: item.TicketCode,
			QRCode:     item.QRCode,
			TicketName: item.TicketName,
		})
	}

	res := posdto.CashSaleResponse{
		BookingID:        result.Booking.ID,
		BookingReference: result.Booking.BookingReference,
		PaymentID:        result.Payment.ID,
		PaymentReference: result.Payment.ProviderReference,
		TotalAmount:      result.Payment.Amount,
		Currency:         "ETB",
		Tickets:          tickets,
		IssuedTickets:    issued,
	}

	response.Created(c, "Sale completed successfully", res)
}

func (h *Handler) ListEvents(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	events, err := h.listEvents.Execute(c.Request.Context(), userID)
	if err != nil {
		log.Printf("pos handler list events error: %v", err)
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

	response.OK(c, "POS events retrieved successfully", items)
}

func (h *Handler) ListMySales(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	sales, err := h.listSales.Execute(c.Request.Context(), userID)
	if err != nil {
		log.Printf("pos handler list my sales error: %v", err)
		response.InternalServerError(c)
		return
	}

	items := make([]posdto.POSSaleResponse, 0, len(sales))
	for _, sale := range sales {
		saleItems := make([]posdto.SaleItemSummaryResponse, 0, len(sale.Items))
		for _, item := range sale.Items {
			saleItems = append(saleItems, posdto.SaleItemSummaryResponse{
				TicketTypeID: item.TicketTypeID,
				TicketName:   item.TicketName,
				Quantity:     item.Quantity,
				UnitPrice:    item.UnitPrice,
				Subtotal:     item.Subtotal,
			})
		}
		items = append(items, posdto.POSSaleResponse{
			ID:               sale.ID,
			BookingReference: sale.BookingReference,
			EventID:          sale.EventID,
			EventTitle:       sale.EventTitle,
			OperatorID:       sale.OperatorID,
			BuyerName:        sale.BuyerName,
			TotalAmount:      sale.TotalAmount,
			Currency:         sale.Currency,
			PaymentMethod:    sale.PaymentMethod,
			Status:           sale.Status,
			Items:            saleItems,
			CreatedAt:        sale.CreatedAt,
		})
	}

	response.OK(c, "POS sales retrieved successfully", items)
}


