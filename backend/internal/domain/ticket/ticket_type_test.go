package ticket

import (
	"errors"
	"testing"
	"time"
)

func validTicketType() *TicketType {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	return &TicketType{
		EventID:       "event-1",
		Name:          "Regular",
		Type:          TypeRegular,
		Price:         2000,
		QuantityTotal: 10,
		MaxPerOrder:   4,
		SalesStartsAt: &start,
		SalesEndsAt:   &end,
		IsActive:      true,
	}
}

func TestTicketTypeValidate(t *testing.T) {
	valid := validTicketType()
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}

	valid.Price = -1
	if err := valid.Validate(); !errors.Is(err, ErrInvalidPrice) {
		t.Fatalf("expected price error, got %v", err)
	}

	over := validTicketType()
	over.QuantitySold = 8
	over.QuantityReserved = 3
	if err := over.Validate(); !errors.Is(err, ErrInsufficientInventory) {
		t.Fatalf("expected inventory error, got %v", err)
	}

	badPeriod := validTicketType()
	end := badPeriod.SalesStartsAt.Add(-time.Hour)
	badPeriod.SalesEndsAt = &end
	if err := badPeriod.Validate(); !errors.Is(err, ErrInvalidSalesPeriod) {
		t.Fatalf("expected sales period error, got %v", err)
	}

	zeroMax := validTicketType()
	zeroMax.MaxPerOrder = 0
	if err := zeroMax.Validate(); !errors.Is(err, ErrInvalidMaxPerOrder) {
		t.Fatalf("expected max per order error, got %v", err)
	}
}

func TestTicketTypeCanSell(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	tt := validTicketType()
	tt.QuantitySold = 6
	tt.QuantityReserved = 2

	if got := tt.AvailableQuantity(); got != 2 {
		t.Fatalf("expected 2 available, got %d", got)
	}
	if err := tt.CanSell(2, now); err != nil {
		t.Fatal(err)
	}
	if err := tt.CanSell(3, now); !errors.Is(err, ErrInsufficientInventory) {
		t.Fatalf("expected insufficient inventory, got %v", err)
	}
	if err := tt.CanSell(0, now); !errors.Is(err, ErrInvalidQuantity) {
		t.Fatalf("expected invalid quantity, got %v", err)
	}
	if err := tt.CanSell(5, now); !errors.Is(err, ErrExceedsMaxPerOrder) {
		t.Fatalf("expected max per order, got %v", err)
	}

	tt.Deactivate()
	if err := tt.CanSell(1, now); !errors.Is(err, ErrTicketTypeInactive) {
		t.Fatalf("expected inactive, got %v", err)
	}
	tt.Activate()

	before := tt.SalesStartsAt.Add(-time.Minute)
	if err := tt.CanSell(1, before); !errors.Is(err, ErrSalesPeriodClosed) {
		t.Fatalf("expected closed before start, got %v", err)
	}
	after := tt.SalesEndsAt.Add(time.Minute)
	if err := tt.CanSell(1, after); !errors.Is(err, ErrSalesPeriodClosed) {
		t.Fatalf("expected closed after end, got %v", err)
	}
}

func TestTicketTypeInventoryMoves(t *testing.T) {
	tt := validTicketType()

	if err := tt.Reserve(0); !errors.Is(err, ErrInvalidQuantity) {
		t.Fatalf("expected invalid quantity, got %v", err)
	}
	if err := tt.Reserve(11); !errors.Is(err, ErrInsufficientInventory) {
		t.Fatalf("expected insufficient inventory, got %v", err)
	}
	if err := tt.Reserve(4); err != nil {
		t.Fatal(err)
	}
	if tt.QuantityReserved != 4 || tt.AvailableQuantity() != 6 {
		t.Fatalf("unexpected reservation state: sold=%d reserved=%d", tt.QuantitySold, tt.QuantityReserved)
	}

	if err := tt.ConfirmSale(5); !errors.Is(err, ErrInsufficientReservedQuantity) {
		t.Fatalf("expected insufficient reserved, got %v", err)
	}
	if err := tt.ConfirmSale(3); err != nil {
		t.Fatal(err)
	}
	if tt.QuantityReserved != 1 || tt.QuantitySold != 3 {
		t.Fatalf("unexpected confirm state: sold=%d reserved=%d", tt.QuantitySold, tt.QuantityReserved)
	}

	if err := tt.ReleaseReservation(1); err != nil {
		t.Fatal(err)
	}
	if tt.QuantityReserved != 0 || tt.AvailableQuantity() != 7 {
		t.Fatalf("unexpected release state: available=%d reserved=%d", tt.AvailableQuantity(), tt.QuantityReserved)
	}
}
