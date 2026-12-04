package pos

import (
	"context"
	"errors"

	posdomain "github.com/Sam44556/ticket-booking/backend/internal/domain/pos"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StaffRepository struct {
	db *pgxpool.Pool
}

func NewStaffRepository(db *pgxpool.Pool) *StaffRepository {
	return &StaffRepository{db: db}
}

var _ posdomain.Repository = (*StaffRepository)(nil)

func mapDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrStaffAlreadyExists
	}

	return err
}

const staffColumns = `
	id,
	organizer_id,
	user_id,
	assigned_by,
	staff_role,
	created_at
`

// CREATE STAFF
func (r *StaffRepository) Create(
	ctx context.Context,
	staff *posdomain.Staff,
) error {
	query := `
		INSERT INTO organizer_staff (
			id,
			organizer_id,
			user_id,
			assigned_by,
			staff_role
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		staff.ID,
		staff.OrganizerID,
		staff.UserID,
		staff.AssignedBy,
		staff.StaffRole,
	)

	return mapDatabaseError(err)
}

// GET STAFF BY ID
func (r *StaffRepository) GetByID(
	ctx context.Context,
	id string,
) (*posdomain.Staff, error) {
	query := `SELECT ` + staffColumns + `
		FROM organizer_staff
		WHERE id = $1
	`

	var row staffRow

	err := r.db.QueryRow(ctx, query, id).Scan(
		&row.ID,
		&row.OrganizerID,
		&row.UserID,
		&row.AssignedBy,
		&row.Role,
		&row.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrStaffNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// GET STAFF BY USER AND ORGANIZER
func (r *StaffRepository) GetByUserAndOrganizer(
	ctx context.Context,
	userID string,
	organizerID string,
) (*posdomain.Staff, error) {
	query := `SELECT ` + staffColumns + `
		FROM organizer_staff
		WHERE user_id = $1 AND organizer_id = $2
	`

	var row staffRow

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		organizerID,
	).Scan(
		&row.ID,
		&row.OrganizerID,
		&row.UserID,
		&row.AssignedBy,
		&row.Role,
		&row.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrStaffNotFound
	}

	if err != nil {
		return nil, err
	}

	return row.toDomain(), nil
}

// GET ALL STAFF FOR AN ORGANIZER
func (r *StaffRepository) GetByOrganizerID(
	ctx context.Context,
	organizerID string,
) ([]*posdomain.Staff, error) {
	query := `SELECT ` + staffColumns + `
		FROM organizer_staff
		WHERE organizer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	staffList := make([]*posdomain.Staff, 0)

	for rows.Next() {
		var row staffRow

		err := rows.Scan(
			&row.ID,
			&row.OrganizerID,
			&row.UserID,
			&row.AssignedBy,
			&row.Role,
			&row.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		staffList = append(staffList, row.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return staffList, nil
}

// UPDATE STAFF ROLE
func (r *StaffRepository) UpdateRole(
	ctx context.Context,
	id string,
	role posdomain.StaffRole,
) error {
	query := `
		UPDATE organizer_staff
		SET staff_role = $1
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, role, id)
	if err != nil {
		return mapDatabaseError(err)
	}

	if result.RowsAffected() == 0 {
		return ErrStaffNotFound
	}

	return nil
}

// DELETE STAFF
func (r *StaffRepository) Delete(
	ctx context.Context,
	id string,
) error {
	query := `DELETE FROM organizer_staff WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrStaffNotFound
	}

	return nil
}
