package payout

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/payout"
	payoutdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payout"
	payoutdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/payout"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	request    *payout.RequestPayoutUseCase
	get        *payout.GetPayoutUseCase
	list       *payout.ListPayoutsUseCase
	approve    *payout.ApprovePayoutUseCase
	reject     *payout.RejectPayoutUseCase
	markPaid   *payout.MarkPayoutPaidUseCase
	markFailed *payout.MarkPayoutFailedUseCase
}

func NewHandler(
	request *payout.RequestPayoutUseCase,
	get *payout.GetPayoutUseCase,
	list *payout.ListPayoutsUseCase,
	approve *payout.ApprovePayoutUseCase,
	reject *payout.RejectPayoutUseCase,
	markPaid *payout.MarkPayoutPaidUseCase,
	markFailed *payout.MarkPayoutFailedUseCase,
) *Handler {
	return &Handler{
		request:    request,
		get:        get,
		list:       list,
		approve:    approve,
		reject:     reject,
		markPaid:   markPaid,
		markFailed: markFailed,
	}
}

// RequestPayout handles POST /payouts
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
		if err == payout.ErrInvalidPayout {
			response.ValidationFail(c, "Invalid payout request")
			return
		}
		if err == payout.ErrOrganizerNotFound {
			response.NotFound(c, "Organizer account not found")
			return
		}
		if err == payout.ErrUnauthorized {
			response.Forbidden(c, "Organizer approval required")
			return
		}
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

// GetPayout handles GET /payouts/:id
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

// ListPayouts handles GET /payouts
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
		response.InternalServerError(c)
		return
	}

	var items []payoutdto.PayoutResponse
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

// ApprovePayout handles POST /payouts/:id/approve (admin only)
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

// RejectPayout handles POST /payouts/:id/reject (admin only)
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

// MarkPaid handles POST /payouts/:id/mark-paid (admin only)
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

// MarkFailed handles POST /payouts/:id/mark-failed (admin only)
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

