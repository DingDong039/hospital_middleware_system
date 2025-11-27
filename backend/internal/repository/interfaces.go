package repository

import (
	"context"

	"github.com/agnos-hospital/backend/internal/domain"
)

// HospitalRepository defines operations for hospital data access
type HospitalRepository interface {
	FindByCode(ctx context.Context, code string) (*domain.Hospital, error)
	FindByID(ctx context.Context, id string) (*domain.Hospital, error)
	FindAll(ctx context.Context, activeOnly bool) ([]domain.Hospital, error)
}

// StaffRepository defines operations for staff data access
type StaffRepository interface {
	Create(ctx context.Context, staff *domain.Staff) error
	FindByUsername(ctx context.Context, username string) (*domain.Staff, error)
	FindByID(ctx context.Context, id string) (*domain.Staff, error)
	UpdateLastLogin(ctx context.Context, id string) error
	ExistsByUsername(ctx context.Context, username string) (bool, error)
}

// PatientRepository defines operations for patient data access
type PatientRepository interface {
	Search(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error)
	Create(ctx context.Context, patient *domain.Patient) error
	Update(ctx context.Context, patient *domain.Patient) error
	FindByHNAndHospital(ctx context.Context, hn, hospitalID string) (*domain.Patient, error)
	Upsert(ctx context.Context, patient *domain.Patient) error
}
