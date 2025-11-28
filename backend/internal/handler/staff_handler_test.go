package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/agnos-hospital/backend/internal/repository"
	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// Mock repositories for creating real service
type mockStaffRepo struct {
	createFunc           func(ctx context.Context, staff *domain.Staff) error
	findByUsernameFunc   func(ctx context.Context, username string) (*domain.Staff, error)
	existsByUsernameFunc func(ctx context.Context, username string) (bool, error)
	updateLastLoginFunc  func(ctx context.Context, id string) error
}

func (m *mockStaffRepo) Create(ctx context.Context, staff *domain.Staff) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, staff)
	}
	staff.ID = "staff-1"
	staff.CreatedAt = time.Now()
	staff.UpdatedAt = time.Now()
	return nil
}

func (m *mockStaffRepo) FindByUsername(ctx context.Context, username string) (*domain.Staff, error) {
	if m.findByUsernameFunc != nil {
		return m.findByUsernameFunc(ctx, username)
	}
	return nil, nil
}

func (m *mockStaffRepo) FindByID(ctx context.Context, id string) (*domain.Staff, error) {
	return nil, nil
}

func (m *mockStaffRepo) UpdateLastLogin(ctx context.Context, id string) error {
	if m.updateLastLoginFunc != nil {
		return m.updateLastLoginFunc(ctx, id)
	}
	return nil
}

func (m *mockStaffRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	if m.existsByUsernameFunc != nil {
		return m.existsByUsernameFunc(ctx, username)
	}
	return false, nil
}

type mockHospitalRepo struct {
	findByCodeFunc func(ctx context.Context, code string) (*domain.Hospital, error)
	findAllFunc    func(ctx context.Context, activeOnly bool) ([]domain.Hospital, error)
}

func (m *mockHospitalRepo) FindByCode(ctx context.Context, code string) (*domain.Hospital, error) {
	if m.findByCodeFunc != nil {
		return m.findByCodeFunc(ctx, code)
	}
	return nil, nil
}

func (m *mockHospitalRepo) FindByID(ctx context.Context, id string) (*domain.Hospital, error) {
	return nil, nil
}

func (m *mockHospitalRepo) FindAll(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
	if m.findAllFunc != nil {
		return m.findAllFunc(ctx, activeOnly)
	}
	return nil, nil
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func createMockStaffService(staffRepo repository.StaffRepository, hospitalRepo repository.HospitalRepository) *service.StaffService {
	authService := service.NewAuthService("test-secret", time.Hour*24)
	return service.NewStaffService(staffRepo, hospitalRepo, authService)
}

func TestStaffHandlerCreate(t *testing.T) {
	tests := []struct {
		name           string
		body           map[string]interface{}
		setupMock      func(*mockStaffRepo, *mockHospitalRepo)
		wantStatusCode int
		wantSuccess    bool
	}{
		{
			name: "Valid creation",
			body: map[string]interface{}{
				"hospital_code": "HOSP_A",
				"username":      "john.doe",
				"password":      "SecurePassword123",
				"role":          "staff",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return &domain.Hospital{
						ID:       "hosp-1",
						Code:     "HOSP_A",
						NameTH:   "โรงพยาบาล A",
						NameEN:   "Hospital A",
						IsActive: true,
					}, nil
				}
				sr.existsByUsernameFunc = func(ctx context.Context, username string) (bool, error) {
					return false, nil
				}
			},
			wantStatusCode: http.StatusCreated,
			wantSuccess:    true,
		},
		{
			name: "Duplicate username",
			body: map[string]interface{}{
				"hospital_code": "HOSP_A",
				"username":      "existing.user",
				"password":      "password123",
				"role":          "staff",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return &domain.Hospital{
						ID:   "hosp-1",
						Code: "HOSP_A",
					}, nil
				}
				sr.existsByUsernameFunc = func(ctx context.Context, username string) (bool, error) {
					return true, nil
				}
			},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
		},
		{
			name: "Invalid hospital",
			body: map[string]interface{}{
				"hospital_code": "INVALID",
				"username":      "john.doe",
				"password":      "password123",
				"role":          "staff",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return nil, nil
				}
			},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
		},
		{
			name: "Empty username",
			body: map[string]interface{}{
				"hospital_code": "HOSP_A",
				"username":      "",
				"password":      "password123",
				"role":          "staff",
			},
			setupMock:      func(sr *mockStaffRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
		},
		{
			name: "Short password",
			body: map[string]interface{}{
				"hospital_code": "HOSP_A",
				"username":      "john.doe",
				"password":      "12345",
				"role":          "staff",
			},
			setupMock:      func(sr *mockStaffRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
		},
		{
			name: "Missing hospital_code",
			body: map[string]interface{}{
				"username": "john.doe",
				"password": "password123",
				"role":     "staff",
			},
			setupMock:      func(sr *mockStaffRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			staffRepo := &mockStaffRepo{}
			hospitalRepo := &mockHospitalRepo{}
			tt.setupMock(staffRepo, hospitalRepo)

			staffService := createMockStaffService(staffRepo, hospitalRepo)
			handler := NewStaffHandler(staffService)
			router := setupTestRouter()
			router.POST("/staff/create", handler.Create)

			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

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
		})
	}
}

func TestStaffHandlerLogin(t *testing.T) {
	authSvc := service.NewAuthService("test-secret", time.Hour*24)
	correctPassword, _ := authSvc.HashPassword("correct_password")

	tests := []struct {
		name           string
		body           map[string]interface{}
		setupMock      func(*mockStaffRepo, *mockHospitalRepo)
		wantStatusCode int
		wantSuccess    bool
		checkToken     bool
	}{
		{
			name: "Valid login",
			body: map[string]interface{}{
				"username":      "john.doe",
				"password":      "correct_password",
				"hospital_code": "HOSP_A",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return &domain.Hospital{
						ID:     "hosp-1",
						Code:   "HOSP_A",
						NameTH: "โรงพยาบาล A",
						NameEN: "Hospital A",
					}, nil
				}
				sr.findByUsernameFunc = func(ctx context.Context, username string) (*domain.Staff, error) {
					return &domain.Staff{
						ID:           "staff-1",
						HospitalID:   "hosp-1",
						Username:     "john.doe",
						PasswordHash: correctPassword,
						IsActive:     true,
						Hospital: &domain.Hospital{
							ID:     "hosp-1",
							Code:   "HOSP_A",
							NameTH: "โรงพยาบาล A",
							NameEN: "Hospital A",
						},
					}, nil
				}
			},
			wantStatusCode: http.StatusOK,
			wantSuccess:    true,
			checkToken:     true,
		},
		{
			name: "Invalid credentials - wrong password",
			body: map[string]interface{}{
				"username":      "john.doe",
				"password":      "wrong_password",
				"hospital_code": "HOSP_A",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return &domain.Hospital{ID: "hosp-1", Code: "HOSP_A"}, nil
				}
				sr.findByUsernameFunc = func(ctx context.Context, username string) (*domain.Staff, error) {
					return &domain.Staff{
						ID:           "staff-1",
						HospitalID:   "hosp-1",
						Username:     "john.doe",
						PasswordHash: correctPassword,
						IsActive:     true,
					}, nil
				}
			},
			wantStatusCode: http.StatusUnauthorized,
			wantSuccess:    false,
			checkToken:     false,
		},
		{
			name: "Invalid credentials - user not found",
			body: map[string]interface{}{
				"username":      "nonexistent",
				"password":      "password",
				"hospital_code": "HOSP_A",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return &domain.Hospital{ID: "hosp-1", Code: "HOSP_A"}, nil
				}
				sr.findByUsernameFunc = func(ctx context.Context, username string) (*domain.Staff, error) {
					return nil, nil
				}
			},
			wantStatusCode: http.StatusUnauthorized,
			wantSuccess:    false,
			checkToken:     false,
		},
		{
			name: "Inactive account",
			body: map[string]interface{}{
				"username":      "inactive.user",
				"password":      "correct_password",
				"hospital_code": "HOSP_A",
			},
			setupMock: func(sr *mockStaffRepo, hr *mockHospitalRepo) {
				hr.findByCodeFunc = func(ctx context.Context, code string) (*domain.Hospital, error) {
					return &domain.Hospital{ID: "hosp-1", Code: "HOSP_A"}, nil
				}
				sr.findByUsernameFunc = func(ctx context.Context, username string) (*domain.Staff, error) {
					return &domain.Staff{
						ID:           "staff-1",
						HospitalID:   "hosp-1",
						Username:     "inactive.user",
						PasswordHash: correctPassword,
						IsActive:     false,
					}, nil
				}
			},
			wantStatusCode: http.StatusUnauthorized,
			wantSuccess:    false,
			checkToken:     false,
		},
		{
			name: "Missing username",
			body: map[string]interface{}{
				"password":      "password",
				"hospital_code": "HOSP_A",
			},
			setupMock:      func(sr *mockStaffRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
			checkToken:     false,
		},
		{
			name: "Missing password",
			body: map[string]interface{}{
				"username":      "john.doe",
				"hospital_code": "HOSP_A",
			},
			setupMock:      func(sr *mockStaffRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
			checkToken:     false,
		},
		{
			name: "Missing hospital_code",
			body: map[string]interface{}{
				"username": "john.doe",
				"password": "password",
			},
			setupMock:      func(sr *mockStaffRepo, hr *mockHospitalRepo) {},
			wantStatusCode: http.StatusBadRequest,
			wantSuccess:    false,
			checkToken:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			staffRepo := &mockStaffRepo{}
			hospitalRepo := &mockHospitalRepo{}
			tt.setupMock(staffRepo, hospitalRepo)

			staffService := createMockStaffService(staffRepo, hospitalRepo)
			handler := NewStaffHandler(staffService)
			router := setupTestRouter()
			router.POST("/staff/login", handler.Login)

			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/staff/login", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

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

			if tt.checkToken {
				if data, ok := response["data"].(map[string]interface{}); ok {
					if token, ok := data["token"].(string); ok {
						if token == "" {
							t.Error("Token should not be empty on successful login")
						}
					} else {
						t.Error("Token not found in response")
					}
				} else {
					t.Error("Data not found in response")
				}
			}
		})
	}
}

func TestStaffHandlerCreate_InternalError(t *testing.T) {
	staffRepo := &mockStaffRepo{
		createFunc: func(ctx context.Context, staff *domain.Staff) error {
			return errors.New("database connection failed")
		},
	}
	hospitalRepo := &mockHospitalRepo{
		findByCodeFunc: func(ctx context.Context, code string) (*domain.Hospital, error) {
			return &domain.Hospital{ID: "hosp-1", Code: "HOSP_A"}, nil
		},
	}

	staffService := createMockStaffService(staffRepo, hospitalRepo)
	handler := NewStaffHandler(staffService)
	router := setupTestRouter()
	router.POST("/staff/create", handler.Create)

	body := map[string]interface{}{
		"hospital_code": "HOSP_A",
		"username":      "john.doe",
		"password":      "password123",
		"role":          "staff",
	}

	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/staff/create", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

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
