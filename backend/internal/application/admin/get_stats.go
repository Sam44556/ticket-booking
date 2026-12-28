package admin

import "context"

type PlatformStats struct {
	TotalEvents      int64
	TotalRevenue     int64
	TotalTicketsSold int64
	TotalBookings    int64
}

type StatsRepository interface {
	GetPlatformStats(ctx context.Context) (*PlatformStats, error)
}

type GetStatsUseCase struct {
	repo StatsRepository
}

func NewGetStatsUseCase(repo StatsRepository) *GetStatsUseCase {
	return &GetStatsUseCase{repo: repo}
}

func (uc *GetStatsUseCase) Execute(ctx context.Context) (*PlatformStats, error) {
	return uc.repo.GetPlatformStats(ctx)
}
