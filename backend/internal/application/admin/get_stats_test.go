package admin

import (
	"context"
	"errors"
	"testing"
)

type fakeStatsRepo struct {
	stats *PlatformStats
	err   error
}

func (f *fakeStatsRepo) GetPlatformStats(_ context.Context) (*PlatformStats, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.stats, nil
}

func TestGetStatsUseCase(t *testing.T) {
	expected := &PlatformStats{
		TotalEvents:      4,
		TotalRevenue:     150000,
		TotalTicketsSold: 12,
		TotalBookings:    5,
	}
	uc := NewGetStatsUseCase(&fakeStatsRepo{stats: expected})

	got, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *got != *expected {
		t.Fatalf("got %+v, want %+v", got, expected)
	}

	errRepo := &fakeStatsRepo{err: errors.New("db failure")}
	if _, err := NewGetStatsUseCase(errRepo).Execute(context.Background()); err == nil {
		t.Fatal("expected error from repository")
	}
}
