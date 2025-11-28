package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/agnos-hospital/backend/internal/repository"
	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// Mock patient repository
type mockPatientRepo struct {
	searchFunc func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error)
}

func (m *mockPatientRepo) Search(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
	if m.searchFunc != nil {
		return m.searchFunc(ctx, criteria)
	}
	return []domain.Patient{}, nil
}

func (m *mockPatientRepo) Create(ctx context.Context, patient *domain.Patient) error {
	return nil
}

func (m *mockPatientRepo) Update(ctx context.Context, patient *domain.Patient) error {
	return nil
}

func (m *mockPatientRepo) FindByHNAndHospital(ctx context.Context, hn, hospitalID string) (*domain.Patient, error) {
	return nil, nil
}

func (m *mockPatientRepo) Upsert(ctx context.Context, patient *domain.Patient) error {
	return nil
}

func createMockPatientService(patientRepo repository.PatientRepository, hospitalRepo repository.HospitalRepository) *service.PatientService {
	return service.NewPatientService(patientRepo, hospitalRepo, nil)
}

func TestPatientHandlerSearch(t *testing.T) {
	nationalID := "1234567890123"
	firstName := "สมชาย"

	tests := []struct {
		name           string
		hospitalID     string
		queryParams    map[string]string
		setupMock      func(*mockPatientRepo, *mockHospitalRepo)
		wantStatusCode int
		wantSuccess    bool
		wantTotal      int
	}{
		{
			name:       "Valid search by national_id - found",
			hospitalID: "hosp-1",
			queryParams: map[string]string{
				"national_id": nationalID,
			},
			setupMock: func(pr *mockPatientRepo, hr *mockHospitalRepo) {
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
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantTotal:      1,
		},
		{
			name:       "Valid search by national_id - not found",
			hospitalID: "hosp-1",
			queryParams: map[string]string{
				"national_id": "9999999999999",
			},
			setupMock: func(pr *mockPatientRepo, hr *mockHospitalRepo) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					return []domain.Patient{}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantTotal:      0,
		},
		{
			name:       "Valid search by name - multiple results",
			hospitalID: "hosp-1",
			queryParams: map[string]string{
				"first_name": firstName,
			},
			setupMock: func(pr *mockPatientRepo, hr *mockHospitalRepo) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					return []domain.Patient{
						{
							ID:          "patient-1",
							HospitalID:  "hosp-1",
							PatientHN:   "HN001",
							FirstNameTH: &firstName,
						},
						{
							ID:          "patient-2",
							HospitalID:  "hosp-1",
							PatientHN:   "HN002",
							FirstNameTH: &firstName,
						},
					}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantTotal:      2,
		},
		{
			name:       "Search with multiple criteria",
			hospitalID: "hosp-1",
			queryParams: map[string]string{
				"first_name":    "John",
				"last_name":     "Doe",
				"date_of_birth": "1990-01-01",
			},
			setupMock: func(pr *mockPatientRepo, hr *mockHospitalRepo) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					firstName := "John"
					return []domain.Patient{
						{
							ID:          "patient-1",
							HospitalID:  "hosp-1",
							PatientHN:   "HN001",
							FirstNameEN: &firstName,
						},
					}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantTotal:      1,
		},
		{
			name:        "Empty search criteria - validation error",
			hospitalID:  "hosp-1",
			queryParams: map[string]string{},
			setupMock:   func(pr *mockPatientRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
			wantTotal:      0,
		},
		{
			name:       "Search without hospital_id in context - unauthorized",
			hospitalID: "",
			queryParams: map[string]string{
				"national_id": nationalID,
			},
			setupMock:      func(pr *mockPatientRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusUnauthorized,
			wantSuccess:    false,
			wantTotal:      0,
		},
		{
			name:       "Search by phone number",
			hospitalID: "hosp-1",
			queryParams: map[string]string{
				"phone_number": "0812345678",
			},
			setupMock: func(pr *mockPatientRepo, hr *mockHospitalRepo) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					phone := "0812345678"
					return []domain.Patient{
						{
							ID:          "patient-1",
							HospitalID:  "hosp-1",
							PatientHN:   "HN001",
							PhoneNumber: &phone,
						},
					}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantTotal:      1,
		},
		{
			name:       "Search by email",
			hospitalID: "hosp-1",
			queryParams: map[string]string{
				"email": "test@example.com",
			},
			setupMock: func(pr *mockPatientRepo, hr *mockHospitalRepo) {
				pr.searchFunc = func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
					email := "test@example.com"
					return []domain.Patient{
						{
							ID:         "patient-1",
							HospitalID: "hosp-1",
							PatientHN:  "HN001",
							Email:      &email,
						},
					}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantTotal:      1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patientRepo := &mockPatientRepo{}
			hospitalRepo := &mockHospitalRepo{}
			tt.setupMock(patientRepo, hospitalRepo)

			patientService := createMockPatientService(patientRepo, hospitalRepo)
			handler := NewPatientHandler(patientService)
			router := setupTestRouter()
			router.GET("/patient/search", handler.Search)

			// Build query string
			req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
			q := req.URL.Query()
			for k, v := range tt.queryParams {
				q.Add(k, v)
			}
			req.URL.RawQuery = q.Encode()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Set hospital_id in context if provided
			if tt.hospitalID != "" {
				c.Set("hospital_id", tt.hospitalID)
			}

			handler.Search(c)

			if w.Code != tt.wantStatusCode {
				t.Errorf("Status code = %d, want %d", w.Code, tt.wantStatusCode)
			}

			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to unmarshal response: %v", err)
			}

			if success, ok := response["success"].(bool); ok {
				if success != tt.wantSuccess {
					t.Errorf("Success = %v, want %v", success, tt.wantSuccess)
				}
			}

			if tt.wantSuccess {
				if data, ok := response["data"].(map[string]interface{}); ok {
					if total, ok := data["total"].(float64); ok {
						if int(total) != tt.wantTotal {
							t.Errorf("Total = %d, want %d", int(total), tt.wantTotal)
						}
					}
				}
			}
		})
	}
}

func TestPatientHandlerSearch_InternalError(t *testing.T) {
	patientRepo := &mockPatientRepo{
		searchFunc: func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
			return nil, errors.New("database connection failed")
		},
	}
	hospitalRepo := &mockHospitalRepo{}

	patientService := createMockPatientService(patientRepo, hospitalRepo)
	handler := NewPatientHandler(patientService)
	router := setupTestRouter()
	router.GET("/patient/search", handler.Search)

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id=1234567890123", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("hospital_id", "hosp-1")

	handler.Search(c)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if success, ok := response["success"].(bool); ok && success {
		t.Error("Success should be false for internal error")
	}
}

func TestPatientHandlerSearch_HospitalIsolation(t *testing.T) {
	// Test that patients are properly filtered by hospital_id
	nationalID := "1234567890123"

	patientRepo := &mockPatientRepo{
		searchFunc: func(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error) {
			// Verify that hospital_id is passed in criteria
			if criteria.HospitalID != "hosp-2" {
				t.Errorf("Expected hospital_id = hosp-2, got %s", criteria.HospitalID)
			}
			// Return empty for different hospital
			return []domain.Patient{}, nil
		},
	}
	hospitalRepo := &mockHospitalRepo{}

	patientService := createMockPatientService(patientRepo, hospitalRepo)
	handler := NewPatientHandler(patientService)

	req := httptest.NewRequest(http.MethodGet, "/patient/search?national_id="+nationalID, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("hospital_id", "hosp-2") // Different hospital

	handler.Search(c)

	if w.Code != http.StatusOK {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusOK)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if data, ok := response["data"].(map[string]interface{}); ok {
		if total, ok := data["total"].(float64); ok {
			if int(total) != 0 {
				t.Errorf("Should not find patients from other hospital, got total = %d", int(total))
			}
		}
	}
}
