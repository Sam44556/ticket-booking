package admin

import (
	"context"

	adminapp "github.com/Sam44556/ticket-booking/backend/internal/application/admin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

var _ adminapp.StatsRepository = (*AdminRepository)(nil)

func (r *AdminRepository) GetPlatformStats(ctx context.Context) (*adminapp.PlatformStats, error) {
	query := `
		SELECT
			(SELECT COUNT(*) FROM events) AS total_events,
			(SELECT COALESCE(SUM(total_amount)::bigint, 0::bigint) FROM bookings WHERE status = 'confirmed') AS total_revenue,
			(SELECT COALESCE(SUM(bi.quantity), 0::bigint)
			 FROM booking_items bi
			 JOIN bookings b ON b.id = bi.booking_id
			 WHERE b.status = 'confirmed') AS total_tickets_sold,
			(SELECT COUNT(*) FROM bookings WHERE status = 'confirmed') AS total_bookings
	`

	stats := &adminapp.PlatformStats{}
	err := r.db.QueryRow(ctx, query).Scan(
		&stats.TotalEvents,
		&stats.TotalRevenue,
		&stats.TotalTicketsSold,
		&stats.TotalBookings,
	)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
