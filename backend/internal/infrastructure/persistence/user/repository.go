package user

import (
	"context"
	"errors"

	userdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/user"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// Compile-time check:
// Confirms that UserRepository satisfies the domain interface.
var _ userdomain.Repository = (*UserRepository)(nil)

// CREATE USER
func (r *UserRepository) Create(
	ctx context.Context,
	user *userdomain.User,
) error {

	query := `
		INSERT INTO users (
			id,
			full_name,
			email,
			phone,
			password_hash,
			role,
			is_active
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		user.ID,
		user.FullName,
		user.Email,
		user.Phone,
		user.PasswordHash,
		user.Role,
		user.IsActive,
	)

	return mapDatabaseError(err)
}

// GET USER BY ID
func (r *UserRepository) GetByID(
	ctx context.Context,
	id string,
) (*userdomain.User, error) {

	query := `
		SELECT
			id,
			full_name,
			email,
			phone,
			password_hash,
			role,
			is_active,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
	`

	var row userRow

	err := r.db.QueryRow(ctx, query, id).Scan(
		&row.ID,
		&row.FullName,
		&row.Email,
		&row.Phone,
		&row.PasswordHash,
		&row.Role,
		&row.IsActive,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, userdomain.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// GET USER BY EMAIL
func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*userdomain.User, error) {

	query := `
		SELECT
			id,
			full_name,
			email,
			phone,
			password_hash,
			role,
			is_active,
			created_at,
			updated_at
		FROM users
		WHERE email = $1
	`

	var row userRow

	err := r.db.QueryRow(ctx, query, email).Scan(
		&row.ID,
		&row.FullName,
		&row.Email,
		&row.Phone,
		&row.PasswordHash,
		&row.Role,
		&row.IsActive,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, userdomain.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// UPDATE USER
func (r *UserRepository) Update(
	ctx context.Context,
	user *userdomain.User,
) error {

	query := `
		UPDATE users
		SET
			full_name = $1,
			email = $2,
			phone = $3,
			password_hash = $4,
			role = $5,
			is_active = $6,
			updated_at = NOW()
		WHERE id = $7
	`

	result, err := r.db.Exec(
		ctx,
		query,
		user.FullName,
		user.Email,
		user.Phone,
		user.PasswordHash,
		user.Role,
		user.IsActive,
		user.ID,
	)

	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return userdomain.ErrUserNotFound
	}

	return nil
}

// EXISTS BY EMAIL
func (r *UserRepository) ExistsByEmail(
	ctx context.Context,
	email string,
) (bool, error) {

	query := `
		SELECT EXISTS(
			SELECT 1
			FROM users
			WHERE email = $1
		)
	`

	var exists bool

	err := r.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
