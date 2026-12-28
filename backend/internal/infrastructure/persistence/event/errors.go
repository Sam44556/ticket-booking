package event

import (
	"errors"

	eventdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/event"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrEventNotFound = eventdomain.ErrEventNotFound

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return errors.New("event already exists")
		}
	}

	return err
}
