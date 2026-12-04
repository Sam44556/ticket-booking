package organizer

import (
	"context"
	"database/sql"
	"errors"

	organizerdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/organizer"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrganizerRepository struct {
	db *pgxpool.Pool
}

func NewOrganizerRepository(db *pgxpool.Pool) *OrganizerRepository {
	return &OrganizerRepository{
		db: db,
	}
}

// Compile-time interface check.
var _ organizerdomain.Repository = (*OrganizerRepository)(nil)

// CREATE ORGANIZER
func (r *OrganizerRepository) Create(
	ctx context.Context,
	organizer *organizerdomain.Organizer,
) error {

	query := `
		INSERT INTO organizers (
			id,
			user_id,
			organization_name,
			contact_email,
			contact_phone,
			description,
			address,
			verification_status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		organizer.ID,
		organizer.UserID,
		organizer.OrganizationName,
		sqlNullString(organizer.ContactEmail),
		sqlNullString(organizer.ContactPhone),
		sqlNullString(organizer.Description),
		sqlNullString(organizer.Address),
		organizer.VerificationStatus,
	)

	return mapDatabaseError(err)
}

// GET ORGANIZER BY ID
func (r *OrganizerRepository) GetByID(
	ctx context.Context,
	id string,
) (*organizerdomain.Organizer, error) {

	query := `
		SELECT
			id,
			user_id,
			organization_name,
			contact_email,
			contact_phone,
			description,
			address,
			verification_status,
			created_at,
			updated_at
		FROM organizers
		WHERE id = $1
	`

	var row organizerRow

	err := r.db.QueryRow(ctx, query, id).Scan(
		&row.ID,
		&row.UserID,
		&row.OrganizationName,
		&row.ContactEmail,
		&row.ContactPhone,
		&row.Description,
		&row.Address,
		&row.VerificationStatus,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, organizerdomain.ErrOrganizerNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// GET ORGANIZER BY USER ID
func (r *OrganizerRepository) GetByUserID(
	ctx context.Context,
	userID string,
) (*organizerdomain.Organizer, error) {

	query := `
		SELECT
			id,
			user_id,
			organization_name,
			contact_email,
			contact_phone,
			description,
			address,
			verification_status,
			created_at,
			updated_at
		FROM organizers
		WHERE user_id = $1
	`

	var row organizerRow

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&row.ID,
		&row.UserID,
		&row.OrganizationName,
		&row.ContactEmail,
		&row.ContactPhone,
		&row.Description,
		&row.Address,
		&row.VerificationStatus,
		&row.CreatedAt,
		&row.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, organizerdomain.ErrOrganizerNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// UPDATE ORGANIZER
func (r *OrganizerRepository) Update(
	ctx context.Context,
	organizer *organizerdomain.Organizer,
) error {

	query := `
		UPDATE organizers
		SET
			organization_name = $1,
			contact_email = $2,
			contact_phone = $3,
			description = $4,
			address = $5,
			verification_status = $6,
			updated_at = NOW()
		WHERE id = $7
	`

	result, err := r.db.Exec(
		ctx,
		query,
		organizer.OrganizationName,
		sqlNullString(organizer.ContactEmail),
		sqlNullString(organizer.ContactPhone),
		sqlNullString(organizer.Description),
		sqlNullString(organizer.Address),
		organizer.VerificationStatus,
		organizer.ID,
	)

	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return organizerdomain.ErrOrganizerNotFound
	}

	return nil
}

// Helper function to convert empty strings to NULL for database
func sqlNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}
