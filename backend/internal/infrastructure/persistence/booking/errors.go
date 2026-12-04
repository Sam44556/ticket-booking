package booking

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrBookingNotFound       = errors.New("booking not found")
	ErrBookingAlreadyExists  = errors.New("booking already exists")
	ErrInventoryUnavailable  = errors.New("not enough tickets available")
	ErrBookingNotPending     = errors.New("booking is not pending")
	ErrBookingNotExpired     = errors.New("booking has not expired")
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
