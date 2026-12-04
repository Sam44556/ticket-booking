package ticket

import "time"

type Type string

const (
	TypeRegular   Type = "regular"
	TypeVIP       Type = "vip"
	TypeEarlyBird Type = "early_bird"
	TypeOther     Type = "other"
)

type TicketType struct {
	ID               string
	EventID          string
	Name             string
	Type             Type
	Description      string
	Price            int64 // Price in cents (e.g., 1000 = 10.00 ETB)
	QuantityTotal    int
	QuantitySold     int
	QuantityReserved int
	MaxPerOrder      int
	SalesStartsAt    *time.Time // Can be nil
	SalesEndsAt      *time.Time // Can be nil
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (t *TicketType) Validate() error {
	if t.EventID == "" {
		return ErrEventIDRequired
	}

	if t.Name == "" {
		return ErrTicketNameRequired
	}

	if t.Type != TypeRegular &&
		t.Type != TypeVIP &&
		t.Type != TypeEarlyBird &&
		t.Type != TypeOther {
		return ErrInvalidTicketType
	}

	if t.Price < 0 {
		return ErrInvalidPrice
	}

	if t.QuantityTotal < 0 {
		return ErrInvalidQuantity
	}

	if t.QuantitySold < 0 || t.QuantityReserved < 0 {
		return ErrInvalidQuantity
	}

	if t.QuantitySold+t.QuantityReserved > t.QuantityTotal {
		return ErrInsufficientInventory
	}

	if t.MaxPerOrder <= 0 {
		return ErrInvalidMaxPerOrder
	}

	// Sales period validation only if both are set
	if t.SalesStartsAt != nil && t.SalesEndsAt != nil {
		if !t.SalesEndsAt.After(*t.SalesStartsAt) {
			return ErrInvalidSalesPeriod
		}
	}

	return nil
}

func (t *TicketType) AvailableQuantity() int {
	return t.QuantityTotal - t.QuantitySold - t.QuantityReserved
}

func (t *TicketType) CanSell(quantity int, now time.Time) error {
	if !t.IsActive {
		return ErrTicketTypeInactive
	}

	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if quantity > t.MaxPerOrder {
		return ErrExceedsMaxPerOrder
	}

	// Check sales period if set
	if t.SalesStartsAt != nil && now.Before(*t.SalesStartsAt) {
		return ErrSalesPeriodClosed
	}

	if t.SalesEndsAt != nil && !now.Before(*t.SalesEndsAt) {
		return ErrSalesPeriodClosed
	}

	if quantity > t.AvailableQuantity() {
		return ErrInsufficientInventory
	}

	return nil
}

func (t *TicketType) Reserve(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if quantity > t.AvailableQuantity() {
		return ErrInsufficientInventory
	}

	t.QuantityReserved += quantity
	return nil
}

func (t *TicketType) ConfirmSale(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if quantity > t.QuantityReserved {
		return ErrInsufficientReservedQuantity
	}

	t.QuantityReserved -= quantity
	t.QuantitySold += quantity

	return nil
}

func (t *TicketType) ReleaseReservation(quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if quantity > t.QuantityReserved {
		return ErrInsufficientReservedQuantity
	}

	t.QuantityReserved -= quantity
	return nil
}

func (t *TicketType) Activate() {
	t.IsActive = true
}

func (t *TicketType) Deactivate() {
	t.IsActive = false
}
