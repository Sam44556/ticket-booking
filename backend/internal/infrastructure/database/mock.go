package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewMockPool creates a mock database pool for demo mode
// This allows the application to run without a real database
func NewMockPool(ctx context.Context) *pgxpool.Pool {
	// In demo mode, we return nil which signals mock usage
	// Repositories should handle nil pool and use in-memory storage
	return nil
}

// InMemoryDB holds in-memory data for demo mode
type InMemoryDB struct {
	Users       map[string]interface{}
	Organizers  map[string]interface{}
	Events      map[string]interface{}
	Tickets     map[string]interface{}
	Bookings    map[string]interface{}
	Payments    map[string]interface{}
	Payouts     map[string]interface{}
	POS         map[string]interface{}
	CheckIns    map[string]interface{}
}

// NewInMemoryDB creates a new in-memory database
func NewInMemoryDB() *InMemoryDB {
	return &InMemoryDB{
		Users:      make(map[string]interface{}),
		Organizers: make(map[string]interface{}),
		Events:     make(map[string]interface{}),
		Tickets:    make(map[string]interface{}),
		Bookings:   make(map[string]interface{}),
		Payments:   make(map[string]interface{}),
		Payouts:    make(map[string]interface{}),
		POS:        make(map[string]interface{}),
		CheckIns:   make(map[string]interface{}),
	}
}
