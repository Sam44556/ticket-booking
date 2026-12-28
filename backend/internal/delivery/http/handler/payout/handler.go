package payout

import (
	"errors"
	"log"
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/payout"
	payoutdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/payout"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	request    *payout.RequestPayoutUseCase
	getBalance *payout.GetOrganizerBalanceUseCase
	get        *payout.GetPayoutUseCase
	list       *payout.ListPayoutsUseCase
	approve    *payout.ApprovePayoutUseCase
	reject     *payout.RejectPayoutUseCase
	markPaid   *payout.MarkPayoutPaidUseCase
	markFailed *payout.MarkPayoutFailedUseCase
}

func NewHandler(
	request *payout.RequestPayoutUseCase,
	getBalance *payout.GetOrganizerBalanceUseCase,
	get *payout.GetPayoutUseCase,
	list *payout.ListPayoutsUseCase,
	approve *payout.ApprovePayoutUseCase,
	reject *payout.RejectPayoutUseCase,
	markPaid *payout.MarkPayoutPaidUseCase,
	markFailed *payout.MarkPayoutFailedUseCase,
) *Handler {
	return &Handler{
		request:    request,
		getBalance: getBalance,
		get:        get,
		list:       list,
		approve:    approve,
		reject:     reject,
		markPaid:   markPaid,
		markFailed: markFailed,
	}
}

// GetOrganizerBalance returns the authenticated organizer's current balance.
func (h *Handler) GetOrganizerBalance(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	balance, err := h.getBalance.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, payout.ErrOrganizerNotFound) {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if errors.Is(err, payout.ErrUnauthorized) {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		log.Printf("payout.GetOrganizerBalance error: %v", err)
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Operation successful", payoutdto.BalanceResponse{
		OrganizerID:         balance.OrganizerID,
		Currency:            balance.Currency,
		AvailableAmount:     balance.AvailableAmount,
		PendingPayoutAmount: balance.PendingPayoutAmount,
		TotalEarnedAmount:   balance.TotalEarnedAmount,
	})
}

// RequestPayout godoc
// @Summary      Request payout
// @Description  Creates a payout request to withdraw available balance
// @Tags         Payouts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body payoutdto.RequestPayoutRequest true "Payout request details"
// @Success      201 {object} response.SuccessResponse{data=payoutdto.PayoutResponse} "Payout requested successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or insufficient balance"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Organizer access required"
// @Failure      404 {object} response.ErrorResponse "Organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts [post]
func (h *Handler) RequestPayout(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req payoutdto.RequestPayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payout.RequestPayoutInput{
		OrganizerUserID:    userID,
		Amount:             req.Amount,
		Currency:           req.Currency,
		Method:             payoutdomain.PayoutMethod(req.Method),
		DestinationDetails: req.DestinationDetails,
	}

	newPayout, err := h.request.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, payout.ErrInvalidPayout) {
			response.ValidationFail(c, "Invalid payout request")
			return
		}
		if errors.Is(err, payout.ErrInsufficientBalance) {
			response.Fail(c, http.StatusBadRequest, "INSUFFICIENT_BALANCE", "Insufficient available balance")
			return
		}
		if errors.Is(err, payout.ErrOrganizerNotFound) {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if errors.Is(err, payout.ErrUnauthorized) {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		log.Printf("payout.GetOrganizerBalance error: %v", err)
		response.InternalServerError(c)
		return
	}

	res := payoutdto.PayoutResponse{
		ID:                 newPayout.ID,
		PayoutReference:    newPayout.PayoutReference,
		OrganizerID:        newPayout.OrganizerID,
		RequestedBy:        newPayout.RequestedBy,
		Amount:             newPayout.Amount,
		Currency:           newPayout.Currency,
		Method:             string(newPayout.Method),
		Status:             string(newPayout.Status),
		DestinationDetails: newPayout.DestinationDetails,
		CreatedAt:          newPayout.CreatedAt,
		UpdatedAt:          newPayout.UpdatedAt,
	}

	response.Created(c, "Operation successful", res)
}

// GetPayout godoc
// @Summary      Get payout details
// @Description  Returns payout information by ID
// @Tags         Payouts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Payout ID"
// @Success      200 {object} response.SuccessResponse{data=payoutdto.PayoutResponse} "Payout retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Payout ID required"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Organizer or admin access required"
// @Failure      404 {object} response.ErrorResponse "Payout or organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts/{id} [get]
func (h *Handler) GetPayout(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	payoutID := c.Param("id")
	if payoutID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payout ID required")
		return
	}

	payoutData, err := h.get.Execute(c.Request.Context(), userID, payoutID)
	if err != nil {
		if err == payout.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == payout.ErrPayoutNotFound {
			response.NotFound(c, "Payout not found")
			return
		}
		if err == payout.ErrUnauthorized {
			response.Forbidden(c, "Access denied")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := payoutdto.PayoutResponse{
		ID:                 payoutData.ID,
		PayoutReference:    payoutData.PayoutReference,
		OrganizerID:        payoutData.OrganizerID,
		RequestedBy:        payoutData.RequestedBy,
		Amount:             payoutData.Amount,
		Currency:           payoutData.Currency,
		Method:             string(payoutData.Method),
		Status:             string(payoutData.Status),
		DestinationDetails: payoutData.DestinationDetails,
		CreatedAt:          payoutData.CreatedAt,
		UpdatedAt:          payoutData.UpdatedAt,
		ExternalReference:  payoutData.ExternalReference,
		AdminNote:          payoutData.AdminNote,
	}

	response.OK(c, "Operation successful", res)
}

// ListPayouts godoc
// @Summary      List payouts
// @Description  Returns all payouts for the authenticated organizer
// @Tags         Payouts
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=[]payoutdto.PayoutResponse} "Payouts retrieved successfully"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Organizer access required"
// @Failure      404 {object} response.ErrorResponse "Organizer not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts [get]
func (h *Handler) ListPayouts(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	payouts, err := h.list.Execute(c.Request.Context(), userID)
	if err != nil {
		if err == payout.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if errors.Is(err, payout.ErrUnauthorized) {
			response.Forbidden(c, "Organizer approval required")
			return
		}
		log.Printf("payout.ListPayouts error: %v", err)
		response.InternalServerError(c)
		return
	}

	items := make([]payoutdto.PayoutResponse, 0, len(payouts))
	for _, p := range payouts {
		items = append(items, payoutdto.PayoutResponse{
			ID:                 p.ID,
			PayoutReference:    p.PayoutReference,
			OrganizerID:        p.OrganizerID,
			RequestedBy:        p.RequestedBy,
			Amount:             p.Amount,
			Currency:           p.Currency,
			Method:             string(p.Method),
			Status:             string(p.Status),
			DestinationDetails: p.DestinationDetails,
			CreatedAt:          p.CreatedAt,
			UpdatedAt:          p.UpdatedAt,
			ExternalReference:  p.ExternalReference,
			AdminNote:          p.AdminNote,
		})
	}

	response.OK(c, "Operation successful", items)
}

// ApprovePayout godoc
// @Summary      Approve payout (Admin only)
// @Description  Approves a pending payout request
// @Tags         Payouts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Payout ID"
// @Success      200 {object} response.SuccessResponse{data=payoutdto.PayoutResponse} "Payout approved successfully"
// @Failure      400 {object} response.ErrorResponse "Payout ID required or payout not pending"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "Payout not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts/{id}/approve [post]
func (h *Handler) ApprovePayout(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	payoutID := c.Param("id")
	if payoutID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payout ID required")
		return
	}

	approvedPayout, err := h.approve.Execute(c.Request.Context(), userID, payoutID)
	if err != nil {
		if err == payout.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == payout.ErrPayoutNotFound {
			response.NotFound(c, "Payout not found")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := payoutdto.PayoutResponse{
		ID:                 approvedPayout.ID,
		PayoutReference:    approvedPayout.PayoutReference,
		OrganizerID:        approvedPayout.OrganizerID,
		RequestedBy:        approvedPayout.RequestedBy,
		Amount:             approvedPayout.Amount,
		Currency:           approvedPayout.Currency,
		Method:             string(approvedPayout.Method),
		Status:             string(approvedPayout.Status),
		DestinationDetails: approvedPayout.DestinationDetails,
		CreatedAt:          approvedPayout.CreatedAt,
		UpdatedAt:          approvedPayout.UpdatedAt,
		ExternalReference:  approvedPayout.ExternalReference,
		AdminNote:          approvedPayout.AdminNote,
	}

	response.OK(c, "Operation successful", res)
}

// RejectPayout godoc
// @Summary      Reject payout (Admin only)
// @Description  Rejects a pending payout request
// @Tags         Payouts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Payout ID"
// @Success      200 {object} response.SuccessResponse{data=payoutdto.PayoutResponse} "Payout rejected successfully"
// @Failure      400 {object} response.ErrorResponse "Payout ID required or payout not pending"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "Payout not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts/{id}/reject [post]
func (h *Handler) RejectPayout(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	payoutID := c.Param("id")
	if payoutID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payout ID required")
		return
	}

	var req payoutdto.ReviewPayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payout.RejectPayoutInput{
		AdminUserID: userID,
		PayoutID:    payoutID,
		AdminNote:   req.AdminNote,
	}

	rejectedPayout, err := h.reject.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payout.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == payout.ErrPayoutNotFound {
			response.NotFound(c, "Payout not found")
			return
		}
		if err == payout.ErrInvalidPayout {
			response.ValidationFail(c, "Invalid rejection data")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := payoutdto.PayoutResponse{
		ID:                 rejectedPayout.ID,
		PayoutReference:    rejectedPayout.PayoutReference,
		OrganizerID:        rejectedPayout.OrganizerID,
		RequestedBy:        rejectedPayout.RequestedBy,
		Amount:             rejectedPayout.Amount,
		Currency:           rejectedPayout.Currency,
		Method:             string(rejectedPayout.Method),
		Status:             string(rejectedPayout.Status),
		DestinationDetails: rejectedPayout.DestinationDetails,
		CreatedAt:          rejectedPayout.CreatedAt,
		UpdatedAt:          rejectedPayout.UpdatedAt,
		ExternalReference:  rejectedPayout.ExternalReference,
		AdminNote:          rejectedPayout.AdminNote,
	}

	response.OK(c, "Operation successful", res)
}

// MarkPaid godoc
// @Summary      Mark payout as paid (Admin only)
// @Description  Marks an approved payout as paid after bank transfer
// @Tags         Payouts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Payout ID"
// @Success      200 {object} response.SuccessResponse{data=payoutdto.PayoutResponse} "Payout marked as paid"
// @Failure      400 {object} response.ErrorResponse "Payout ID required or payout not approved"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "Payout not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts/{id}/paid [post]
func (h *Handler) MarkPaid(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	payoutID := c.Param("id")
	if payoutID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payout ID required")
		return
	}

	var req payoutdto.MarkPayoutPaidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payout.MarkPayoutPaidInput{
		AdminUserID:       userID,
		PayoutID:          payoutID,
		ExternalReference: req.ExternalReference,
	}

	paidPayout, err := h.markPaid.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payout.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == payout.ErrPayoutNotFound {
			response.NotFound(c, "Payout not found")
			return
		}
		if err == payout.ErrInvalidPayout {
			response.ValidationFail(c, "Invalid payment data")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := payoutdto.PayoutResponse{
		ID:                 paidPayout.ID,
		PayoutReference:    paidPayout.PayoutReference,
		OrganizerID:        paidPayout.OrganizerID,
		RequestedBy:        paidPayout.RequestedBy,
		Amount:             paidPayout.Amount,
		Currency:           paidPayout.Currency,
		Method:             string(paidPayout.Method),
		Status:             string(paidPayout.Status),
		DestinationDetails: paidPayout.DestinationDetails,
		CreatedAt:          paidPayout.CreatedAt,
		UpdatedAt:          paidPayout.UpdatedAt,
		ExternalReference:  paidPayout.ExternalReference,
		AdminNote:          paidPayout.AdminNote,
	}

	response.OK(c, "Operation successful", res)
}

// MarkFailed godoc
// @Summary      Mark payout as failed (Admin only)
// @Description  Marks an approved payout as failed and returns balance
// @Tags         Payouts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Payout ID"
// @Success      200 {object} response.SuccessResponse{data=payoutdto.PayoutResponse} "Payout marked as failed"
// @Failure      400 {object} response.ErrorResponse "Payout ID required or payout not approved"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      404 {object} response.ErrorResponse "Payout not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payouts/{id}/failed [post]
func (h *Handler) MarkFailed(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}

	payoutID := c.Param("id")
	if payoutID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payout ID required")
		return
	}

	var req payoutdto.ReviewPayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payout.MarkPayoutFailedInput{
		AdminUserID: userID,
		PayoutID:    payoutID,
		AdminNote:   req.AdminNote,
	}

	failedPayout, err := h.markFailed.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payout.ErrUnauthorized {
			response.Forbidden(c, "Admin access required")
			return
		}
		if err == payout.ErrPayoutNotFound {
			response.NotFound(c, "Payout not found")
			return
		}
		if err == payout.ErrInvalidPayout {
			response.ValidationFail(c, "Invalid failure data")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := payoutdto.PayoutResponse{
		ID:                 failedPayout.ID,
		PayoutReference:    failedPayout.PayoutReference,
		OrganizerID:        failedPayout.OrganizerID,
		RequestedBy:        failedPayout.RequestedBy,
		Amount:             failedPayout.Amount,
		Currency:           failedPayout.Currency,
		Method:             string(failedPayout.Method),
		Status:             string(failedPayout.Status),
		DestinationDetails: failedPayout.DestinationDetails,
		CreatedAt:          failedPayout.CreatedAt,
		UpdatedAt:          failedPayout.UpdatedAt,
		ExternalReference:  failedPayout.ExternalReference,
		AdminNote:          failedPayout.AdminNote,
	}

	response.OK(c, "Operation successful", res)
}
