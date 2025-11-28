package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agnos-hospital/backend/internal/domain"
)

func TestHospitalHandlerList(t *testing.T) {
	tests := []struct {
		name           string
		setupMock      func(*mockHospitalRepo)
		wantStatusCode int
		wantSuccess    bool
		wantCount      int
	}{
		{
			name: "List all active hospitals - success",
			setupMock: func(hr *mockHospitalRepo) {
				hr.findAllFunc = func(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
					return []domain.Hospital{
						{
							ID:       "hosp-1",
							Code:     "HOSP_A",
							NameTH:   "โรงพยาบาล A",
							NameEN:   "Hospital A",
							IsActive: true,
						},
						{
							ID:       "hosp-2",
							Code:     "HOSP_B",
							NameTH:   "โรงพยาบาล B",
							NameEN:   "Hospital B",
							IsActive: true,
						},
					}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantCount:      2,
		},
		{
			name: "List hospitals - empty list",
			setupMock: func(hr *mockHospitalRepo) {
				hr.findAllFunc = func(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
					return []domain.Hospital{}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			wantCount:      0,
		},
		{
			name: "List hospitals - internal error",
			setupMock: func(hr *mockHospitalRepo) {
				hr.findAllFunc = func(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
					return nil, errors.New("database connection failed")
				}
			},
			wantStatusCode: http.StatusInternalServerError,
			wantSuccess:    false,
			wantCount:      0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hospitalRepo := &mockHospitalRepo{}
			tt.setupMock(hospitalRepo)

			handler := NewHospitalHandler(hospitalRepo)
			router := setupTestRouter()
			router.GET("/hospital/list", handler.List)

			req := httptest.NewRequest(http.MethodGet, "/hospital/list", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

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
				if data, ok := response["data"].([]interface{}); ok {
					if len(data) != tt.wantCount {
						t.Errorf("Hospital count = %d, want %d", len(data), tt.wantCount)
					}
				}
			}
		})
	}
}

func TestHospitalHandlerList_VerifyActiveOnly(t *testing.T) {
	activeOnlyCalled := false

	hospitalRepo := &mockHospitalRepo{
		findAllFunc: func(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
			activeOnlyCalled = true
			if !activeOnly {
				t.Error("Expected activeOnly to be true")
			}
			return []domain.Hospital{
				{
					ID:       "hosp-1",
					Code:     "HOSP_A",
					IsActive: true,
				},
			}, nil
		},
	}

	handler := NewHospitalHandler(hospitalRepo)
	router := setupTestRouter()
	router.GET("/hospital/list", handler.List)

	req := httptest.NewRequest(http.MethodGet, "/hospital/list", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if !activeOnlyCalled {
		t.Error("FindAll was not called")
	}

	if w.Code != http.StatusOK {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusOK)
	}
}
