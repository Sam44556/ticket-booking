package payment

import (
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/payment"
	paymentdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/payment"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/middleware"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	create  *payment.CreatePaymentUseCase
	process *payment.ProcessPaymentUseCase
	get     *payment.GetPaymentUseCase
	list    *payment.ListPaymentsUseCase
	refund  *payment.RefundPaymentUseCase
}

func NewHandler(
	create *payment.CreatePaymentUseCase,
	process *payment.ProcessPaymentUseCase,
	get *payment.GetPaymentUseCase,
	list *payment.ListPaymentsUseCase,
	refund *payment.RefundPaymentUseCase,
) *Handler {
	return &Handler{
		create:  create,
		process: process,
		get:     get,
		list:    list,
		refund:  refund,
	}
}

// Create handles POST /payments
func (h *Handler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req paymentdto.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payment.CreatePaymentInput{
		BookingID:      req.BookingID,
		Method:         req.Method,
		IdempotencyKey: req.IdempotencyKey,
	}

	output, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payment.ErrBookingNotPayable {
			response.Fail(c, http.StatusBadRequest, "Booking cannot be paid", nil)
			return
		}
		if err == payment.ErrBookingExpired {
			response.Fail(c, http.StatusBadRequest, "Booking has expired", nil)
			return
		}
		if err == payment.ErrInvalidPaymentMethod {
			response.ValidationFail(c, "Invalid payment method")
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := paymentdto.PaymentResponse{
		ID:        output.PaymentID,
		Amount:    output.Amount,
		Status:    string(output.Status),
		CreatedAt: output.CreatedAt,
	}

	response.Created(c, res)
}

// Process handles POST /payments/:id/process
func (h *Handler) Process(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "Payment ID required", nil)
		return
	}

	input := payment.ProcessPaymentInput{
		PaymentID: paymentID,
	}

	output, err := h.process.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payment.ErrPaymentNotPending {
			response.Fail(c, http.StatusBadRequest, "Payment is not pending", nil)
			return
		}
		if err == payment.ErrBookingExpired {
			response.Fail(c, http.StatusBadRequest, "Booking has expired", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := paymentdto.PaymentProcessResponse{
		PaymentID: output.PaymentID,
		Status:    string(output.Status),
		UpdatedAt: output.UpdatedAt,
	}

	response.OK(c, res)
}

// Get handles GET /payments/:id
func (h *Handler) Get(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "Payment ID required", nil)
		return
	}

	input := payment.GetPaymentInput{
		PaymentID: paymentID,
	}

	output, err := h.get.Execute(c.Request.Context(), input)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	res := paymentdto.PaymentDetailResponse{
		ID:             output.ID,
		BookingID:      output.BookingID,
		Amount:         output.Amount,
		Method:         string(output.Method),
		Status:         string(output.Status),
		IdempotencyKey: output.IdempotencyKey,
		CreatedAt:      output.CreatedAt,
		UpdatedAt:      output.UpdatedAt,
	}

	response.OK(c, res)
}

// List handles GET /bookings/:bookingId/payments
func (h *Handler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	bookingID := c.Param("bookingId")
	if bookingID == "" {
		response.Fail(c, http.StatusBadRequest, "Booking ID required", nil)
		return
	}

	input := payment.ListPaymentsInput{
		BookingID: bookingID,
		Limit:     20,
		Offset:    0,
	}

	output, err := h.list.Execute(c.Request.Context(), input)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	var items []paymentdto.PaymentListItem
	for _, pmt := range output.Payments {
		items = append(items, paymentdto.PaymentListItem{
			ID:        pmt.ID,
			BookingID: pmt.BookingID,
			Amount:    pmt.Amount,
			Method:    string(pmt.Method),
			Status:    string(pmt.Status),
			CreatedAt: pmt.CreatedAt,
		})
	}

	response.OK(c, items)
}

// Refund handles POST /payments/:id/refund
func (h *Handler) Refund(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.Unauthorized(c, "Authentication required")
		return
	}

	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "Payment ID required", nil)
		return
	}

	input := payment.RefundPaymentInput{
		PaymentID: paymentID,
	}

	output, err := h.refund.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payment.ErrPaymentNotRefundable {
			response.Fail(c, http.StatusBadRequest, "Payment cannot be refunded", nil)
			return
		}
		response.InternalServerError(c, err)
		return
	}

	res := paymentdto.PaymentProcessResponse{
		PaymentID: output.PaymentID,
		Status:    string(output.Status),
		UpdatedAt: output.UpdatedAt,
	}

	response.OK(c, res)
}
