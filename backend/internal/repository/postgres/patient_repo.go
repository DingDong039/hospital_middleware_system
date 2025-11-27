package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PatientRepository struct {
	db *pgxpool.Pool
}

func NewPatientRepository(db *pgxpool.Pool) *PatientRepository {
	return &PatientRepository{db: db}
}

func (r *PatientRepository) Search(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
	query := `
		SELECT id, hospital_id, patient_hn, national_id, passport_id,
			first_name_th, middle_name_th, last_name_th,
			first_name_en, middle_name_en, last_name_en,
			date_of_birth, gender, phone_number, email,
			created_at, updated_at, synced_at
		FROM patients
		WHERE hospital_id = $1
	`

	args := []interface{}{criteria.HospitalID}
	argIdx := 2

	// Build dynamic WHERE clauses
	var conditions []string

	if criteria.NationalID != nil {
		conditions = append(conditions, fmt.Sprintf("national_id = $%d", argIdx))
		args = append(args, *criteria.NationalID)
		argIdx++
	}

	if criteria.PassportID != nil {
		conditions = append(conditions, fmt.Sprintf("passport_id = $%d", argIdx))
		args = append(args, *criteria.PassportID)
		argIdx++
	}

	if criteria.FirstName != nil {
		// Search both Thai and English names with ILIKE for partial match
		conditions = append(conditions, fmt.Sprintf("(first_name_th ILIKE $%d OR first_name_en ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+*criteria.FirstName+"%")
		argIdx++
	}

	if criteria.MiddleName != nil {
		conditions = append(conditions, fmt.Sprintf("(middle_name_th ILIKE $%d OR middle_name_en ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+*criteria.MiddleName+"%")
		argIdx++
	}

	if criteria.LastName != nil {
		conditions = append(conditions, fmt.Sprintf("(last_name_th ILIKE $%d OR last_name_en ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+*criteria.LastName+"%")
		argIdx++
	}

	if criteria.DateOfBirth != nil {
		conditions = append(conditions, fmt.Sprintf("date_of_birth = $%d", argIdx))
		args = append(args, *criteria.DateOfBirth)
		argIdx++
	}

	if criteria.PhoneNumber != nil {
		conditions = append(conditions, fmt.Sprintf("phone_number LIKE $%d", argIdx))
		args = append(args, "%"+*criteria.PhoneNumber+"%")
		argIdx++
	}

	if criteria.Email != nil {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", argIdx))
		args = append(args, "%"+*criteria.Email+"%")
		argIdx++
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY last_name_th, first_name_th LIMIT 100"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []domain.Patient
	for rows.Next() {
		var p domain.Patient
		err := rows.Scan(
			&p.ID,
			&p.HospitalID,
			&p.PatientHN,
			&p.NationalID,
			&p.PassportID,
			&p.FirstNameTH,
			&p.MiddleNameTH,
			&p.LastNameTH,
			&p.FirstNameEN,
			&p.MiddleNameEN,
			&p.LastNameEN,
			&p.DateOfBirth,
			&p.Gender,
			&p.PhoneNumber,
			&p.Email,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.SyncedAt,
		)
		if err != nil {
			return nil, err
		}
		patients = append(patients, p)
	}

	return patients, nil
}

func (r *PatientRepository) Create(ctx context.Context, patient *domain.Patient) error {
	if patient.ID == "" {
		patient.ID = uuid.New().String()
	}

	query := `
		INSERT INTO patients (
			id, hospital_id, patient_hn, national_id, passport_id,
			first_name_th, middle_name_th, last_name_th,
			first_name_en, middle_name_en, last_name_en,
			date_of_birth, gender, phone_number, email, synced_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRow(ctx, query,
		patient.ID,
		patient.HospitalID,
		patient.PatientHN,
		patient.NationalID,
		patient.PassportID,
		patient.FirstNameTH,
		patient.MiddleNameTH,
		patient.LastNameTH,
		patient.FirstNameEN,
		patient.MiddleNameEN,
		patient.LastNameEN,
		patient.DateOfBirth,
		patient.Gender,
		patient.PhoneNumber,
		patient.Email,
		patient.SyncedAt,
	).Scan(&patient.CreatedAt, &patient.UpdatedAt)
}

func (r *PatientRepository) Update(ctx context.Context, patient *domain.Patient) error {
	query := `
		UPDATE patients SET
			national_id = $1,
			passport_id = $2,
			first_name_th = $3,
			middle_name_th = $4,
			last_name_th = $5,
			first_name_en = $6,
			middle_name_en = $7,
			last_name_en = $8,
			date_of_birth = $9,
			gender = $10,
			phone_number = $11,
			email = $12,
			synced_at = $13
		WHERE id = $14
	`

	_, err := r.db.Exec(ctx, query,
		patient.NationalID,
		patient.PassportID,
		patient.FirstNameTH,
		patient.MiddleNameTH,
		patient.LastNameTH,
		patient.FirstNameEN,
		patient.MiddleNameEN,
		patient.LastNameEN,
		patient.DateOfBirth,
		patient.Gender,
		patient.PhoneNumber,
		patient.Email,
		patient.SyncedAt,
		patient.ID,
	)
	return err
}

func (r *PatientRepository) FindByHNAndHospital(ctx context.Context, hn, hospitalID string) (*domain.Patient, error) {
	query := `
		SELECT id, hospital_id, patient_hn, national_id, passport_id,
			first_name_th, middle_name_th, last_name_th,
			first_name_en, middle_name_en, last_name_en,
			date_of_birth, gender, phone_number, email,
			created_at, updated_at, synced_at
		FROM patients
		WHERE patient_hn = $1 AND hospital_id = $2
	`

	var p domain.Patient
	err := r.db.QueryRow(ctx, query, hn, hospitalID).Scan(
		&p.ID,
		&p.HospitalID,
		&p.PatientHN,
		&p.NationalID,
		&p.PassportID,
		&p.FirstNameTH,
		&p.MiddleNameTH,
		&p.LastNameTH,
		&p.FirstNameEN,
		&p.MiddleNameEN,
		&p.LastNameEN,
		&p.DateOfBirth,
		&p.Gender,
		&p.PhoneNumber,
		&p.Email,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.SyncedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}

func (r *PatientRepository) Upsert(ctx context.Context, patient *domain.Patient) error {
	if patient.ID == "" {
		patient.ID = uuid.New().String()
	}

	now := time.Now()
	patient.SyncedAt = &now

	query := `
		INSERT INTO patients (
			id, hospital_id, patient_hn, national_id, passport_id,
			first_name_th, middle_name_th, last_name_th,
			first_name_en, middle_name_en, last_name_en,
			date_of_birth, gender, phone_number, email, synced_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (hospital_id, patient_hn) DO UPDATE SET
			national_id = EXCLUDED.national_id,
			passport_id = EXCLUDED.passport_id,
			first_name_th = EXCLUDED.first_name_th,
			middle_name_th = EXCLUDED.middle_name_th,
			last_name_th = EXCLUDED.last_name_th,
			first_name_en = EXCLUDED.first_name_en,
			middle_name_en = EXCLUDED.middle_name_en,
			last_name_en = EXCLUDED.last_name_en,
			date_of_birth = EXCLUDED.date_of_birth,
			gender = EXCLUDED.gender,
			phone_number = EXCLUDED.phone_number,
			email = EXCLUDED.email,
			synced_at = EXCLUDED.synced_at
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(ctx, query,
		patient.ID,
		patient.HospitalID,
		patient.PatientHN,
		patient.NationalID,
		patient.PassportID,
		patient.FirstNameTH,
		patient.MiddleNameTH,
		patient.LastNameTH,
		patient.FirstNameEN,
		patient.MiddleNameEN,
		patient.LastNameEN,
		patient.DateOfBirth,
		patient.Gender,
		patient.PhoneNumber,
		patient.Email,
		patient.SyncedAt,
	).Scan(&patient.ID, &patient.CreatedAt, &patient.UpdatedAt)
}
