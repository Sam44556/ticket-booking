package user

import (
	"errors"

	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrEmailAlreadyExists = userdomain.ErrUserAlreadyExists
	ErrUserNotFound       = userdomain.ErrUserNotFound
)

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return userdomain.ErrUserAlreadyExists
		}
	}

	return err
}
