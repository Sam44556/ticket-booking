package booking

import (
	"errors"

	bookingdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/booking"
	ticketdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/ticket"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrBookingNotFound      = bookingdomain.ErrBookingNotFound
	ErrBookingAlreadyExists = bookingdomain.ErrBookingAlreadyExists
	ErrInventoryUnavailable = ticketdomain.ErrInsufficientInventory
	ErrBookingNotPending    = bookingdomain.ErrBookingCannotBeCancelled
	ErrBookingNotExpired    = bookingdomain.ErrBookingNotExpired
)

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrBookingAlreadyExists
		}
	}

	return err
}
