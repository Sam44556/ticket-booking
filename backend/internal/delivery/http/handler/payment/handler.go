package payment

import (
	"errors"
	"log"
	"net/http"

	"github.com/Sam44556/ticket-booking/backend/internal/application/payment"
	paymentdto "github.com/Sam44556/ticket-booking/backend/internal/delivery/http/dto/payment"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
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

// Create godoc
// @Summary      Create payment intent
// @Description  Creates a payment record for a booking
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Param        request body paymentdto.CreatePaymentRequest true "Payment details"
// @Success      201 {object} response.SuccessResponse{data=paymentdto.PaymentResponse} "Payment created successfully"
// @Failure      400 {object} response.ErrorResponse "Invalid request data or booking already paid"
// @Failure      404 {object} response.ErrorResponse "Booking not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payments [post]
func (h *Handler) Create(c *gin.Context) {
	var req paymentdto.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationFail(c, err.Error())
		return
	}

	input := payment.CreatePaymentInput{
		BookingID:      req.BookingID,
		Method:         paymentdomain.Method(req.Method),
		IdempotencyKey: req.IdempotencyKey,
	}

	output, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, bookingdomain.ErrBookingNotFound):
			response.NotFound(c, "Booking not found")
		case errors.Is(err, payment.ErrBookingNotPayable):
			response.Fail(c, http.StatusBadRequest, "BOOKING_NOT_PAYABLE", "Booking cannot be paid")
		case errors.Is(err, payment.ErrBookingExpired):
			response.Fail(c, http.StatusBadRequest, "BOOKING_EXPIRED", "Booking has expired")
		case errors.Is(err, payment.ErrInvalidPaymentMethod), errors.Is(err, paymentdomain.ErrInvalidPaymentMethod):
			response.ValidationFail(c, "Invalid payment method")
		case errors.Is(err, paymentdomain.ErrBookingAlreadyPaid), errors.Is(err, paymentdomain.ErrPaymentAlreadyExists):
			response.Fail(c, http.StatusConflict, "PAYMENT_CONFLICT", "A payment already exists for this booking")
		default:
			log.Printf("payment handler create error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := paymentdto.PaymentResponse{
		ID:        output.PaymentID,
		BookingID: req.BookingID,
		Method:    req.Method,
		Amount:    output.Amount,
		Currency:  "ETB",
		Status:    string(output.Status),
		CreatedAt: output.CreatedAt,
	}

	response.Created(c, "Operation successful", res)
}

// Process godoc
// @Summary      Process payment
// @Description  Processes/simulates a payment and completes the booking
// @Tags         Payments
// @Produce      json
// @Param        id path string true "Payment ID"
// @Success      200 {object} response.SuccessResponse{data=paymentdto.PaymentResponse} "Payment processed successfully"
// @Failure      400 {object} response.ErrorResponse "Payment ID required or payment not pending"
// @Failure      404 {object} response.ErrorResponse "Payment not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payments/{id}/process [post]
func (h *Handler) Process(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payment ID required")
		return
	}

	input := payment.ProcessPaymentInput{PaymentID: paymentID}

	output, err := h.process.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, paymentdomain.ErrPaymentNotFound):
			response.NotFound(c, "Payment not found")
		case errors.Is(err, bookingdomain.ErrBookingNotFound):
			response.NotFound(c, "Booking not found")
		case errors.Is(err, payment.ErrPaymentNotPending):
			response.Fail(c, http.StatusBadRequest, "PAYMENT_NOT_PENDING", "Payment is not pending")
		case errors.Is(err, payment.ErrBookingExpired):
			response.Fail(c, http.StatusBadRequest, "BOOKING_EXPIRED", "Booking has expired")
		default:
			log.Printf("payment handler process error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := paymentdto.PaymentResponse{
		ID:        output.PaymentID,
		Status:    string(output.Status),
		UpdatedAt: output.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}

// Get godoc
// @Summary      Get payment by ID
// @Description  Returns payment details
// @Tags         Payments
// @Produce      json
// @Param        id path string true "Payment ID"
// @Success      200 {object} response.SuccessResponse{data=paymentdto.PaymentResponse} "Payment retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Payment ID required"
// @Failure      404 {object} response.ErrorResponse "Payment not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payments/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payment ID required")
		return
	}

	input := payment.GetPaymentInput{PaymentID: paymentID}

	output, err := h.get.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, paymentdomain.ErrPaymentNotFound) {
			response.NotFound(c, "Payment not found")
			return
		}
		log.Printf("payment handler get error: %v", err)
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

// List godoc
// @Summary      List payments for booking
// @Description  Returns all payments associated with a booking
// @Tags         Payments
// @Produce      json
// @Param        bookingId path string true "Booking ID"
// @Success      200 {object} response.SuccessResponse{data=[]paymentdto.PaymentResponse} "Payments retrieved successfully"
// @Failure      400 {object} response.ErrorResponse "Booking ID required"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /bookings/{bookingId}/payments [get]
func (h *Handler) List(c *gin.Context) {
	bookingID := c.Param("id")
	if bookingID == "" {
		bookingID = c.Param("bookingId")
	}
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
		log.Printf("payment handler list error: %v", err)
		response.InternalServerError(c)
		return
	}

	items := make([]paymentdto.PaymentResponse, 0, len(output.Payments))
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

// Refund godoc
// @Summary      Refund payment
// @Description  Refunds a payment and cancels the booking
// @Tags         Payments
// @Produce      json
// @Param        id path string true "Payment ID"
// @Success      200 {object} response.SuccessResponse{data=paymentdto.PaymentResponse} "Payment refunded successfully"
// @Failure      400 {object} response.ErrorResponse "Payment ID required or payment not succeeded"
// @Failure      404 {object} response.ErrorResponse "Payment not found"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /payments/{id}/refund [post]
func (h *Handler) Refund(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		response.Fail(c, http.StatusBadRequest, "ERROR", "Payment ID required")
		return
	}

	input := payment.RefundPaymentInput{PaymentID: paymentID}

	output, err := h.refund.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, paymentdomain.ErrPaymentNotFound):
			response.NotFound(c, "Payment not found")
		case errors.Is(err, payment.ErrPaymentNotRefundable):
			response.Fail(c, http.StatusBadRequest, "PAYMENT_NOT_REFUNDABLE", "Payment cannot be refunded")
		default:
			log.Printf("payment handler refund error: %v", err)
			response.InternalServerError(c)
		}
		return
	}

	res := paymentdto.PaymentResponse{
		ID:        output.PaymentID,
		Status:    string(output.Status),
		UpdatedAt: output.UpdatedAt,
	}

	response.OK(c, "Operation successful", res)
}


