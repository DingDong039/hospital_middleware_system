package service

import (
	"context"
	"fmt"
	"log"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/agnos-hospital/backend/internal/external"
	"github.com/agnos-hospital/backend/internal/repository"
)

// PatientService handles patient business logic
type PatientService struct {
	patientRepo  repository.PatientRepository
	hospitalRepo repository.HospitalRepository
	hisClient    external.HISClient
}

// NewPatientService creates a new PatientService
func NewPatientService(
	patientRepo repository.PatientRepository,
	hospitalRepo repository.HospitalRepository,
	hisClient external.HISClient,
) *PatientService {
	return &PatientService{
		patientRepo:  patientRepo,
		hospitalRepo: hospitalRepo,
		hisClient:    hisClient,
	}
}

// PatientSearchResult contains search results and metadata
type PatientSearchResult struct {
	Patients []domain.Patient `json:"patients"`
	Total    int              `json:"total"`
	Source   string           `json:"source"` // "local" or "external"
}

// Search searches for patients based on criteria
// Search logic:
// 1. Search local database first
// 2. If not found and has ID criteria (national_id or passport_id), search external HIS
// 3. If found in external HIS, cache to local database
func (s *PatientService) Search(ctx context.Context, criteria *domain.PatientSearchCriteria) (*PatientSearchResult, error) {
	// Validate that at least one search criterion is provided
	if criteria.IsEmpty() {
		return &PatientSearchResult{
			Patients: []domain.Patient{},
			Total:    0,
			Source:   "local",
		}, nil
	}

	// Step 1: Search local database
	patients, err := s.patientRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("local search failed: %w", err)
	}

	// If found in local database, return immediately
	if len(patients) > 0 {
		return &PatientSearchResult{
			Patients: patients,
			Total:    len(patients),
			Source:   "local",
		}, nil
	}

	// Step 2: If not found locally and has ID criteria, try external HIS
	if criteria.HasIDCriteria() && s.hisClient != nil {
		externalResult, err := s.searchExternal(ctx, criteria)
		if err != nil {
			// Log error but don't fail the request
			log.Printf("External HIS search failed: %v", err)
			// Return empty local result
			return &PatientSearchResult{
				Patients: []domain.Patient{},
				Total:    0,
				Source:   "local",
			}, nil
		}

		if externalResult != nil {
			return externalResult, nil
		}
	}

	// No results found
	return &PatientSearchResult{
		Patients: []domain.Patient{},
		Total:    0,
		Source:   "local",
	}, nil
}

// searchExternal searches external HIS and caches result
func (s *PatientService) searchExternal(ctx context.Context, criteria *domain.PatientSearchCriteria) (*PatientSearchResult, error) {
	// Get hospital info to get hospital code
	hospital, err := s.hospitalRepo.FindByID(ctx, criteria.HospitalID)
	if err != nil {
		return nil, fmt.Errorf("failed to get hospital: %w", err)
	}
	if hospital == nil {
		return nil, fmt.Errorf("hospital not found")
	}

	// Determine which ID to use for external search
	var identifier string
	if criteria.NationalID != nil {
		identifier = *criteria.NationalID
	} else if criteria.PassportID != nil {
		identifier = *criteria.PassportID
	} else {
		return nil, nil // No ID criteria, can't search external
	}

	// Call external HIS API with hospital's API endpoint
	externalPatient, err := s.hisClient.SearchPatient(ctx, hospital.APIEndpoint, identifier)
	if err != nil {
		return nil, fmt.Errorf("HIS API call failed: %w", err)
	}

	// Patient not found in external HIS
	if externalPatient == nil {
		return nil, nil
	}

	// Step 3: Cache patient to local database
	// Set hospital_id for the cached patient
	externalPatient.HospitalID = criteria.HospitalID

	// Use Upsert to handle duplicates
	if err := s.patientRepo.Upsert(ctx, externalPatient); err != nil {
		log.Printf("Failed to cache external patient: %v", err)
		// Continue anyway, return the external result
	}

	return &PatientSearchResult{
		Patients: []domain.Patient{*externalPatient},
		Total:    1,
		Source:   "external",
	}, nil
}
