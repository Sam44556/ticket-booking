package booking

type BookingItem struct {
	ID           string
	BookingID    string
	EventID      string
	TicketTypeID string

	Quantity  int
	UnitPrice int64 // Price in cents
	Subtotal  int64 // Price in cents
}

func (i *BookingItem) Validate() error {
	if i.EventID == "" {
		return ErrEventIDRequired
	}

	if i.TicketTypeID == "" {
		return ErrTicketTypeIDRequired
	}

	if i.Quantity <= 0 {
		return ErrInvalidItemQuantity
	}

	if i.UnitPrice < 0 {
		return ErrInvalidItemPrice
	}

	if i.Subtotal != int64(i.Quantity)*i.UnitPrice {
		return ErrInvalidItemSubtotal
	}

	return nil
}

func (i *BookingItem) CalculateSubtotal() int64 {
	return int64(i.Quantity) * i.UnitPrice
}
