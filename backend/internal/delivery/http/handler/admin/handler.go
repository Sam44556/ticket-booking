package admin

import (
	adminapp "github.com/Sam44556/ticket-booking/backend/internal/application/admin"
	"github.com/Sam44556/ticket-booking/backend/internal/delivery/http/response"
	"github.com/gin-gonic/gin"
)

type StatsResponse struct {
	TotalEvents      int64 `json:"total_events"`
	TotalRevenue     int64 `json:"total_revenue"`
	TotalTicketsSold int64 `json:"total_tickets_sold"`
	TotalBookings    int64 `json:"total_bookings"`
}

type Handler struct {
	getStats *adminapp.GetStatsUseCase
}

func NewHandler(getStats *adminapp.GetStatsUseCase) *Handler {
	return &Handler{getStats: getStats}
}

// GetStats godoc
// @Summary      Get platform statistics (Admin only)
// @Description  Returns aggregated event, booking, ticket, and revenue totals
// @Tags         Admin
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.SuccessResponse{data=StatsResponse} "Platform statistics retrieved"
// @Failure      401 {object} response.ErrorResponse "Authentication required"
// @Failure      403 {object} response.ErrorResponse "Admin access required"
// @Failure      500 {object} response.ErrorResponse "Internal server error"
// @Router       /admin/stats [get]
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.getStats.Execute(c.Request.Context())
	if err != nil {
		response.InternalServerError(c)
		return
	}

	response.OK(c, "Platform statistics retrieved", StatsResponse{
		TotalEvents:      stats.TotalEvents,
		TotalRevenue:     stats.TotalRevenue,
		TotalTicketsSold: stats.TotalTicketsSold,
		TotalBookings:    stats.TotalBookings,
	})
}
