package postgres

import (
	"context"
	"errors"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HospitalRepository struct {
	db *pgxpool.Pool
}

func NewHospitalRepository(db *pgxpool.Pool) *HospitalRepository {
	return &HospitalRepository{db: db}
}

func (r *HospitalRepository) FindByCode(ctx context.Context, code string) (*domain.Hospital, error) {
	query := `
		SELECT id, code, name_th, name_en, api_endpoint, is_active, created_at, updated_at
		FROM hospitals
		WHERE code = $1 AND is_active = true
	`

	var h domain.Hospital
	var apiEndpoint *string

	err := r.db.QueryRow(ctx, query, code).Scan(
		&h.ID,
		&h.Code,
		&h.NameTH,
		&h.NameEN,
		&apiEndpoint,
		&h.IsActive,
		&h.CreatedAt,
		&h.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if apiEndpoint != nil {
		h.APIEndpoint = *apiEndpoint
	}

	return &h, nil
}

func (r *HospitalRepository) FindByID(ctx context.Context, id string) (*domain.Hospital, error) {
	query := `
		SELECT id, code, name_th, name_en, api_endpoint, is_active, created_at, updated_at
		FROM hospitals
		WHERE id = $1
	`

	var h domain.Hospital
	var apiEndpoint *string

	err := r.db.QueryRow(ctx, query, id).Scan(
		&h.ID,
		&h.Code,
		&h.NameTH,
		&h.NameEN,
		&apiEndpoint,
		&h.IsActive,
		&h.CreatedAt,
		&h.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if apiEndpoint != nil {
		h.APIEndpoint = *apiEndpoint
	}

	return &h, nil
}

func (r *HospitalRepository) FindAll(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
	query := `
		SELECT id, code, name_th, name_en, api_endpoint, is_active, created_at, updated_at
		FROM hospitals
	`
	if activeOnly {
		query += " WHERE is_active = true"
	}
	query += " ORDER BY code"

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hospitals []domain.Hospital
	for rows.Next() {
		var h domain.Hospital
		var apiEndpoint *string

		err := rows.Scan(
			&h.ID,
			&h.Code,
			&h.NameTH,
			&h.NameEN,
			&apiEndpoint,
			&h.IsActive,
			&h.CreatedAt,
			&h.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if apiEndpoint != nil {
			h.APIEndpoint = *apiEndpoint
		}

		hospitals = append(hospitals, h)
	}

	return hospitals, nil
}
