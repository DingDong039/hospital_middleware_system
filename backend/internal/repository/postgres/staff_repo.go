package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StaffRepository struct {
	db *pgxpool.Pool
}

func NewStaffRepository(db *pgxpool.Pool) *StaffRepository {
	return &StaffRepository{db: db}
}

func (r *StaffRepository) Create(ctx context.Context, staff *domain.Staff) error {
	if staff.ID == "" {
		staff.ID = uuid.New().String()
	}

	query := `
		INSERT INTO staff (id, hospital_id, username, password_hash, first_name, last_name, email, role, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRow(ctx, query,
		staff.ID,
		staff.HospitalID,
		staff.Username,
		staff.PasswordHash,
		staff.FirstName,
		staff.LastName,
		staff.Email,
		staff.Role,
		staff.IsActive,
	).Scan(&staff.CreatedAt, &staff.UpdatedAt)
}

func (r *StaffRepository) FindByUsername(ctx context.Context, username string) (*domain.Staff, error) {
	query := `
		SELECT
			s.id, s.hospital_id, s.username, s.password_hash,
			s.first_name, s.last_name, s.email, s.role, s.is_active,
			s.last_login_at, s.created_at, s.updated_at,
			h.id, h.code, h.name_th, h.name_en, h.is_active
		FROM staff s
		JOIN hospitals h ON s.hospital_id = h.id
		WHERE s.username = $1
	`

	var s domain.Staff
	var h domain.Hospital

	err := r.db.QueryRow(ctx, query, username).Scan(
		&s.ID,
		&s.HospitalID,
		&s.Username,
		&s.PasswordHash,
		&s.FirstName,
		&s.LastName,
		&s.Email,
		&s.Role,
		&s.IsActive,
		&s.LastLoginAt,
		&s.CreatedAt,
		&s.UpdatedAt,
		&h.ID,
		&h.Code,
		&h.NameTH,
		&h.NameEN,
		&h.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	s.Hospital = &h
	return &s, nil
}

func (r *StaffRepository) FindByID(ctx context.Context, id string) (*domain.Staff, error) {
	query := `
		SELECT
			s.id, s.hospital_id, s.username, s.password_hash,
			s.first_name, s.last_name, s.email, s.role, s.is_active,
			s.last_login_at, s.created_at, s.updated_at,
			h.id, h.code, h.name_th, h.name_en, h.is_active
		FROM staff s
		JOIN hospitals h ON s.hospital_id = h.id
		WHERE s.id = $1
	`

	var s domain.Staff
	var h domain.Hospital

	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID,
		&s.HospitalID,
		&s.Username,
		&s.PasswordHash,
		&s.FirstName,
		&s.LastName,
		&s.Email,
		&s.Role,
		&s.IsActive,
		&s.LastLoginAt,
		&s.CreatedAt,
		&s.UpdatedAt,
		&h.ID,
		&h.Code,
		&h.NameTH,
		&h.NameEN,
		&h.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	s.Hospital = &h
	return &s, nil
}

func (r *StaffRepository) UpdateLastLogin(ctx context.Context, id string) error {
	query := `UPDATE staff SET last_login_at = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, time.Now(), id)
	return err
}

func (r *StaffRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM staff WHERE username = $1)`
	var exists bool
	err := r.db.QueryRow(ctx, query, username).Scan(&exists)
	return exists, err
}
