package service

import (
	"context"
	"testing"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
)

// Mock implementations
type mockHospitalRepository struct {
	findByIDFunc   func(ctx context.Context, id string) (*domain.Hospital, error)
	findByCodeFunc func(ctx context.Context, code string) (*domain.Hospital, error)
}

func (m *mockHospitalRepository) FindByID(ctx context.Context, id string) (*domain.Hospital, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockHospitalRepository) FindByCode(ctx context.Context, code string) (*domain.Hospital, error) {
	if m.findByCodeFunc != nil {
		return m.findByCodeFunc(ctx, code)
	}
	return nil, nil
}

func (m *mockHospitalRepository) FindAll(ctx context.Context, activeOnly bool) ([]domain.Hospital, error) {
	return nil, nil
}

type mockStaffRepository struct {
	createFunc          func(ctx context.Context, staff *domain.Staff) error
	findByUsernameFunc  func(ctx context.Context, username string) (*domain.Staff, error)
	findByIDFunc        func(ctx context.Context, id string) (*domain.Staff, error)
	updateLastLoginFunc func(ctx context.Context, id string) error
	existsByUsernameFunc func(ctx context.Context, username string) (bool, error)
}

func (m *mockStaffRepository) Create(ctx context.Context, staff *domain.Staff) error {
	return m.createFunc(ctx, staff)
}

func (m *mockStaffRepository) FindByUsername(ctx context.Context, username string) (*domain.Staff, error) {
	return m.findByUsernameFunc(ctx, username)
}

func (m *mockStaffRepository) FindByID(ctx context.Context, id string) (*domain.Staff, error) {
	return m.findByIDFunc(ctx, id)
}

func (m *mockStaffRepository) UpdateLastLogin(ctx context.Context, id string) error {
	return m.updateLastLoginFunc(ctx, id)
}

func (m *mockStaffRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	return m.existsByUsernameFunc(ctx, username)
}

func TestStaffServiceCreate(t *testing.T) {
	authService := NewAuthService("secret", time.Hour)

	firstName := "John"
	lastName := "Doe"
	email := "john@example.com"

	tests := []struct {
		name    string
		req     *domain.CreateStaffRequest
		wantErr error
	}{
		{
			name: "Valid creation",
			req: &domain.CreateStaffRequest{
				HospitalCode: "HOSP_A",
				Username:     "newuser",
				Password:     "password123",
				FirstName:    &firstName,
				LastName:     &lastName,
				Email:        &email,
				Role:         "staff",
			},
			wantErr: nil,
		},
		{
			name: "Duplicate username",
			req: &domain.CreateStaffRequest{
				HospitalCode: "HOSP_A",
				Username:     "existing-user",
				Password:     "password123",
				Role:         "staff",
			},
			wantErr: ErrUsernameExists,
		},
		{
			name: "Hospital not found",
			req: &domain.CreateStaffRequest{
				HospitalCode: "INVALID",
				Username:     "newuser",
				Password:     "password123",
				Role:         "staff",
			},
			wantErr: ErrHospitalNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHospitalRepo := &mockHospitalRepository{
				findByCodeFunc: func(ctx context.Context, code string) (*domain.Hospital, error) {
					if code == "HOSP_A" {
						return &domain.Hospital{
							ID:       "hosp-1",
							Code:     "HOSP_A",
							NameTH:   "โรงพยาบาล A",
							NameEN:   "Hospital A",
							IsActive: true,
						}, nil
					}
					return nil, nil
				},
			}

			mockStaffRepo := &mockStaffRepository{
				existsByUsernameFunc: func(ctx context.Context, username string) (bool, error) {
					return username == "existing-user", nil
				},
				createFunc: func(ctx context.Context, staff *domain.Staff) error {
					staff.ID = "staff-1"
					staff.CreatedAt = time.Now()
					staff.UpdatedAt = time.Now()
					return nil
				},
			}

			service := NewStaffService(mockStaffRepo, mockHospitalRepo, authService)
			staff, err := service.Create(context.Background(), tt.req)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Create() error = %v, want nil", err)
			}

			if staff == nil {
				t.Error("Create() returned nil staff")
			}

			if staff.Username != tt.req.Username {
				t.Errorf("Username = %s, want %s", staff.Username, tt.req.Username)
			}

			if staff.HospitalID != "hosp-1" {
				t.Errorf("HospitalID = %s, want hosp-1", staff.HospitalID)
			}
		})
	}
}

func TestStaffServiceLogin(t *testing.T) {
	authService := NewAuthService("secret", time.Hour)
	hashedPassword, _ := authService.HashPassword("correctpassword")

	tests := []struct {
		name    string
		req     *domain.LoginRequest
		wantErr error
	}{
		{
			name: "Valid login",
			req: &domain.LoginRequest{
				Username:     "validuser",
				Password:     "correctpassword",
				HospitalCode: "HOSP_A",
			},
			wantErr: nil,
		},
		{
			name: "Invalid username",
			req: &domain.LoginRequest{
				Username:     "invaliduser",
				Password:     "password",
				HospitalCode: "HOSP_A",
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "Invalid password",
			req: &domain.LoginRequest{
				Username:     "validuser",
				Password:     "wrongpassword",
				HospitalCode: "HOSP_A",
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "Hospital not found",
			req: &domain.LoginRequest{
				Username:     "validuser",
				Password:     "correctpassword",
				HospitalCode: "INVALID",
			},
			wantErr: ErrHospitalNotFound,
		},
		{
			name: "Inactive staff",
			req: &domain.LoginRequest{
				Username:     "inactiveuser",
				Password:     "correctpassword",
				HospitalCode: "HOSP_A",
			},
			wantErr: ErrAccountInactive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockHospitalRepo := &mockHospitalRepository{
				findByCodeFunc: func(ctx context.Context, code string) (*domain.Hospital, error) {
					if code == "HOSP_A" {
						return &domain.Hospital{
							ID:       "hosp-1",
							Code:     "HOSP_A",
							NameTH:   "โรงพยาบาล A",
							NameEN:   "Hospital A",
							IsActive: true,
						}, nil
					}
					return nil, nil
				},
			}

			mockStaffRepo := &mockStaffRepository{
				findByUsernameFunc: func(ctx context.Context, username string) (*domain.Staff, error) {
					if username == "validuser" {
						return &domain.Staff{
							ID:           "staff-1",
							HospitalID:   "hosp-1",
							Username:     "validuser",
							PasswordHash: hashedPassword,
							IsActive:     true,
							Hospital: &domain.Hospital{
								ID:   "hosp-1",
								Code: "HOSP_A",
							},
						}, nil
					}
					if username == "inactiveuser" {
						return &domain.Staff{
							ID:           "staff-2",
							HospitalID:   "hosp-1",
							Username:     "inactiveuser",
							PasswordHash: hashedPassword,
							IsActive:     false,
						}, nil
					}
					return nil, nil
				},
				updateLastLoginFunc: func(ctx context.Context, id string) error {
					return nil
				},
			}

			service := NewStaffService(mockStaffRepo, mockHospitalRepo, authService)
			result, err := service.Login(context.Background(), tt.req)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("Login() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Login() error = %v, want nil", err)
			}

			if result == nil {
				t.Error("Login() returned nil result")
			}

			if result.Token == "" {
				t.Error("Login() returned empty token")
			}

			if result.Staff.Username != tt.req.Username {
				t.Errorf("Staff username = %s, want %s", result.Staff.Username, tt.req.Username)
			}
		})
	}
}
