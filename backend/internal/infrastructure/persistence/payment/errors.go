package payment

import (
	"errors"

	paymentdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/payment"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrPaymentNotFound      = paymentdomain.ErrPaymentNotFound
	ErrPaymentAlreadyExists = paymentdomain.ErrPaymentAlreadyExists
)

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrPaymentAlreadyExists
		}
	}

	return err
}
