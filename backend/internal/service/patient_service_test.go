package service

import (
	"context"
	"testing"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
)

// Mock Patient Repository
type mockPatientRepository struct {
	searchFunc func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error)
	upsertFunc func(ctx context.Context, patient *domain.Patient) error
}

func (m *mockPatientRepository) Search(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
	if m.searchFunc != nil {
		return m.searchFunc(ctx, criteria)
	}
	return []domain.Patient{}, nil
}

func (m *mockPatientRepository) Upsert(ctx context.Context, patient *domain.Patient) error {
	if m.upsertFunc != nil {
		return m.upsertFunc(ctx, patient)
	}
	return nil
}

func (m *mockPatientRepository) Create(ctx context.Context, patient *domain.Patient) error {
	return nil
}

func (m *mockPatientRepository) Update(ctx context.Context, patient *domain.Patient) error {
	return nil
}

func (m *mockPatientRepository) FindByHNAndHospital(ctx context.Context, hn, hospitalID string) (*domain.Patient, error) {
	return nil, nil
}

// Mock HIS Client
type mockHISClient struct {
	searchPatientFunc func(ctx context.Context, endpoint, identifier string) (*domain.Patient, error)
}

func (m *mockHISClient) SearchPatient(ctx context.Context, endpoint, identifier string) (*domain.Patient, error) {
	if m.searchPatientFunc != nil {
		return m.searchPatientFunc(ctx, endpoint, identifier)
	}
	return nil, nil
}

func TestPatientServiceSearch(t *testing.T) {
	nationalID := "1234567890123"
	firstName := "สมชาย"
	lastName := "ใจดี"
	invalidNationalID := "9999999999999"

	tests := []struct {
		name            string
		criteria        *domain.PatientSearchCriteria
		wantCount       int
		wantSource      string
		setupMocks      func(*mockPatientRepository, *mockHospitalRepository, *mockHISClient)
	}{
		{
			name: "Empty criteria - return empty result",
			criteria: &domain.PatientSearchCriteria{
				HospitalID: "hosp-1",
			},
			wantCount:  0,
			wantSource: "local",
			setupMocks: func(pr *mockPatientRepository, hr *mockHospitalRepository, hc *mockHISClient) {
				// No setup needed
			},
		},
		{
			name: "Search by national_id - found in local",
			criteria: &domain.PatientSearchCriteria{
				HospitalID: "hosp-1",
				NationalID: &nationalID,
			},
			wantCount:  1,
			wantSource: "local",
			setupMocks: func(pr *mockPatientRepository, hr *mockHospitalRepository, hc *mockHISClient) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					return []domain.Patient{
						{
							ID:         "patient-1",
							HospitalID: "hosp-1",
							PatientHN:  "HN001",
							NationalID: &nationalID,
						},
					}, nil
				}
			},
		},
		{
			name: "Search by national_id - not found in local",
			criteria: &domain.PatientSearchCriteria{
				HospitalID: "hosp-1",
				NationalID: &invalidNationalID,
			},
			wantCount:  0,
			wantSource: "local",
			setupMocks: func(pr *mockPatientRepository, hr *mockHospitalRepository, hc *mockHISClient) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					return []domain.Patient{}, nil
				}
				hr.findByIDFunc = func(ctx context.Context, id string) (*domain.Hospital, error) {
					return &domain.Hospital{
						ID:          "hosp-1",
						Code:        "HOSP_A",
						APIEndpoint: "https://his.hospital-a.com",
					}, nil
				}
				hc.searchPatientFunc = func(ctx context.Context, endpoint, identifier string) (*domain.Patient, error) {
					return nil, nil // Not found in external HIS
				}
			},
		},
		{
			name: "Search by national_id - found in external HIS",
			criteria: &domain.PatientSearchCriteria{
				HospitalID: "hosp-1",
				NationalID: &nationalID,
			},
			wantCount:  1,
			wantSource: "external",
			setupMocks: func(pr *mockPatientRepository, hr *mockHospitalRepository, hc *mockHISClient) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					return []domain.Patient{}, nil // Not in local
				}
				hr.findByIDFunc = func(ctx context.Context, id string) (*domain.Hospital, error) {
					return &domain.Hospital{
						ID:          "hosp-1",
						Code:        "HOSP_A",
						APIEndpoint: "https://his.hospital-a.com",
					}, nil
				}
				hc.searchPatientFunc = func(ctx context.Context, endpoint, identifier string) (*domain.Patient, error) {
					return &domain.Patient{
						ID:         "patient-external",
						PatientHN:  "HN999",
						NationalID: &nationalID,
					}, nil
				}
				pr.upsertFunc = func(ctx context.Context, patient *domain.Patient) error {
					return nil // Cache successful
				}
			},
		},
		{
			name: "Search by name - found multiple",
			criteria: &domain.PatientSearchCriteria{
				HospitalID: "hosp-1",
				FirstName:  &firstName,
				LastName:   &lastName,
			},
			wantCount:  2,
			wantSource: "local",
			setupMocks: func(pr *mockPatientRepository, hr *mockHospitalRepository, hc *mockHISClient) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					return []domain.Patient{
						{
							ID:          "patient-1",
							HospitalID:  "hosp-1",
							PatientHN:   "HN001",
							FirstNameTH: &firstName,
							LastNameTH:  &lastName,
						},
						{
							ID:          "patient-2",
							HospitalID:  "hosp-1",
							PatientHN:   "HN002",
							FirstNameTH: &firstName,
							LastNameTH:  &lastName,
						},
					}, nil
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockPatientRepo := &mockPatientRepository{}
			mockHospitalRepo := &mockHospitalRepository{}
			mockHISClient := &mockHISClient{}

			tt.setupMocks(mockPatientRepo, mockHospitalRepo, mockHISClient)

			service := NewPatientService(mockPatientRepo, mockHospitalRepo, mockHISClient)
			result, err := service.Search(context.Background(), tt.criteria)

			if err != nil {
				t.Fatalf("Search() error = %v, want nil", err)
			}

			if result == nil {
				t.Fatal("Search() returned nil result")
			}

			if result.Total != tt.wantCount {
				t.Errorf("Total = %d, want %d", result.Total, tt.wantCount)
			}

			if len(result.Patients) != tt.wantCount {
				t.Errorf("len(Patients) = %d, want %d", len(result.Patients), tt.wantCount)
			}

			if result.Source != tt.wantSource {
				t.Errorf("Source = %s, want %s", result.Source, tt.wantSource)
			}
		})
	}
}

func TestPatientServiceSearchExternal_HospitalIsolation(t *testing.T) {
	nationalID := "1234567890123"

	// Test that patients are isolated by hospital_id
	t.Run("Cannot find patient from other hospital", func(t *testing.T) {
		mockPatientRepo := &mockPatientRepository{
			searchFunc: func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
				// Simulate searching in hosp-2 database, but patient belongs to hosp-1
				if criteria.HospitalID == "hosp-2" {
					return []domain.Patient{}, nil // No results
				}
				return []domain.Patient{
					{
						ID:         "patient-1",
						HospitalID: "hosp-1", // Different hospital
						NationalID: &nationalID,
					},
				}, nil
			},
		}

		mockHospitalRepo := &mockHospitalRepository{
			findByIDFunc: func(ctx context.Context, id string) (*domain.Hospital, error) {
				if id == "hosp-2" {
					return &domain.Hospital{
						ID:          "hosp-2",
						Code:        "HOSP_B",
						APIEndpoint: "https://his.hospital-b.com",
					}, nil
				}
				return nil, nil
			},
		}

		mockHISClient := &mockHISClient{
			searchPatientFunc: func(ctx context.Context, endpoint, identifier string) (*domain.Patient, error) {
				return nil, nil // Not in external HIS either
			},
		}

		service := NewPatientService(mockPatientRepo, mockHospitalRepo, mockHISClient)
		criteria := &domain.PatientSearchCriteria{
			HospitalID: "hosp-2",
			NationalID: &nationalID,
		}

		result, err := service.Search(context.Background(), criteria)

		if err != nil {
			t.Fatalf("Search() error = %v, want nil", err)
		}

		if result.Total != 0 {
			t.Errorf("Should not find patients from other hospital, got %d results", result.Total)
		}
	})
}

func TestPatientServiceSearch_CacheFromExternal(t *testing.T) {
	nationalID := "1234567890123"
	cached := false

	mockPatientRepo := &mockPatientRepository{
		searchFunc: func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
			return []domain.Patient{}, nil // Not found locally first time
		},
		upsertFunc: func(ctx context.Context, patient *domain.Patient) error {
			cached = true
			if patient.HospitalID != "hosp-1" {
				t.Errorf("Cached patient should have HospitalID = hosp-1, got %s", patient.HospitalID)
			}
			return nil
		},
	}

	mockHospitalRepo := &mockHospitalRepository{
		findByIDFunc: func(ctx context.Context, id string) (*domain.Hospital, error) {
			return &domain.Hospital{
				ID:          "hosp-1",
				Code:        "HOSP_A",
				APIEndpoint: "https://his.hospital-a.com",
			}, nil
		},
	}

	mockHISClient := &mockHISClient{
		searchPatientFunc: func(ctx context.Context, endpoint, identifier string) (*domain.Patient, error) {
			return &domain.Patient{
				PatientHN:  "HN999",
				NationalID: &nationalID,
			}, nil
		},
	}

	service := NewPatientService(mockPatientRepo, mockHospitalRepo, mockHISClient)
	criteria := &domain.PatientSearchCriteria{
		HospitalID: "hosp-1",
		NationalID: &nationalID,
	}

	result, err := service.Search(context.Background(), criteria)

	if err != nil {
		t.Fatalf("Search() error = %v, want nil", err)
	}

	if !cached {
		t.Error("Patient should have been cached to local database")
	}

	if result.Source != "external" {
		t.Errorf("Source should be external, got %s", result.Source)
	}
}

func TestPatientServiceSearch_DateCriteria(t *testing.T) {
	dob := "1990-01-15"
	firstName := "John"

	mockPatientRepo := &mockPatientRepository{
		searchFunc: func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
			// Verify date format is passed correctly
			if criteria.DateOfBirth != nil && *criteria.DateOfBirth == dob {
				dobTime, _ := time.Parse("2006-01-02", dob)
				return []domain.Patient{
					{
						ID:          "patient-1",
						HospitalID:  "hosp-1",
						FirstNameEN: &firstName,
						DateOfBirth: &dobTime,
					},
				}, nil
			}
			return []domain.Patient{}, nil
		},
	}

	service := NewPatientService(mockPatientRepo, &mockHospitalRepository{}, nil)
	criteria := &domain.PatientSearchCriteria{
		HospitalID:  "hosp-1",
		DateOfBirth: &dob,
		FirstName:   &firstName,
	}

	result, err := service.Search(context.Background(), criteria)

	if err != nil {
		t.Fatalf("Search() error = %v, want nil", err)
	}

	if result.Total != 1 {
		t.Errorf("Should find 1 patient with matching DOB, got %d", result.Total)
	}
}
