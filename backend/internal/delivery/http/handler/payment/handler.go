package payment

import (
	"net/http"

	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
	"github.com/Sam44556/ticket-booking/backend/internal/application/payment"
	paymentdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/payment"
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
	var req paymentdto.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payment.CreatePaymentInput{
		BookingID:      req.BookingID,
		Method: paymentdomain.Method(req.Method),	}

	output, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payment.ErrBookingNotPayable {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Booking cannot be paid")
			return
		}
		if err == payment.ErrBookingExpired {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Booking has expired")
			return
		}
		if err == payment.ErrInvalidPaymentMethod {
			response.ValidationFail(c, "Invalid payment method")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := paymentdto.PaymentResponse{
		ID:        output.PaymentID,
		Amount:    output.Amount,
		Status:    string(output.Status),
		CreatedAt: output.CreatedAt,
	}

	response.Created(c, "Operation successful", res)
}

// Process handles POST /payments/:id/process
func (h *Handler) Process(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payment ID required")
		return
	}

	input := payment.ProcessPaymentInput{	}

	output, err := h.process.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payment.ErrPaymentNotPending {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Payment is not pending")
			return
		}
		if err == payment.ErrBookingExpired {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Booking has expired")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := paymentdto.PaymentResponse{		Status:    string(output.Status),
		UpdatedAt: output.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// Get handles GET /payments/:id
func (h *Handler) Get(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payment ID required")
		return
	}

	input := payment.GetPaymentInput{	}

	output, err := h.get.Execute(c.Request.Context(), input)
	if err != nil {
		response.InternalServerError(c)
		return
	}

	res := paymentdto.PaymentResponse{
		ID:             output.ID,
		BookingID:      output.BookingID,
		Amount:         output.Amount,
		Method:         string(output.Method),
		Status:         string(output.Status),		CreatedAt:      output.CreatedAt,
		UpdatedAt:      output.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// List handles GET /bookings/:bookingId/payments
func (h *Handler) List(c *gin.Context) {
	bookingID := c.Param("bookingId")
	if bookingID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Booking ID required")
		return
	}

	input := payment.ListPaymentsInput{
		BookingID: bookingID,
		Limit:     20,
		Offset:    0,
	}

	output, err := h.list.Execute(c.Request.Context(), input)
	if err != nil {
		response.InternalServerError(c)
		return
	}

	var items []paymentdto.PaymentResponse
	for _, pmt := range output.Payments {
		items = append(items, paymentdto.PaymentResponse{
			ID:        pmt.ID,
			BookingID: pmt.BookingID,
			Amount:    pmt.Amount,
			Method:    string(pmt.Method),
			Status:    string(pmt.Status),
			CreatedAt: pmt.CreatedAt,
		})
	}

	response.OK(c, "Operation successful", items)
}

// Refund handles POST /payments/:id/refund
func (h *Handler) Refund(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payment ID required")
		return
	}

	input := payment.RefundPaymentInput{	}

	output, err := h.refund.Execute(c.Request.Context(), input)
	if err != nil {
		if err == payment.ErrPaymentNotRefundable {
			response.Fail(c, http.StatusBadRequest, "ERROR", "Payment cannot be refunded")
			return
		}
		response.InternalServerError(c)
		return
	}

	res := paymentdto.PaymentResponse{		Status:    string(output.Status),
		UpdatedAt: output.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}


