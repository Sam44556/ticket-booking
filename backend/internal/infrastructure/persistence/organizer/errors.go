package organizer

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrOrganizerAlreadyExists = errors.New("organizer already exists")
)

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrOrganizerAlreadyExists
		}
	}

	return err
}
