package event

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var ErrEventNotFound = errors.New("event not found")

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
