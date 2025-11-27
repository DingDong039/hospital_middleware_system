package service

import (
	"context"
	"errors"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/agnos-hospital/backend/internal/repository"
)

var (
	ErrUsernameExists     = errors.New("username already exists")
	ErrHospitalNotFound   = errors.New("hospital not found")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrHospitalMismatch   = errors.New("staff not assigned to this hospital")
	ErrAccountInactive    = errors.New("account is inactive")
)

// LoginResult represents the result of a successful login
type LoginResult struct {
	Token     string        `json:"token"`
	ExpiresAt time.Time     `json:"expires_at"`
	Staff     *domain.Staff `json:"staff"`
}

// StaffService handles staff business logic
type StaffService struct {
	staffRepo    repository.StaffRepository
	hospitalRepo repository.HospitalRepository
	authService  *AuthService
}

// NewStaffService creates a new StaffService
func NewStaffService(
	staffRepo repository.StaffRepository,
	hospitalRepo repository.HospitalRepository,
	authService *AuthService,
) *StaffService {
	return &StaffService{
		staffRepo:    staffRepo,
		hospitalRepo: hospitalRepo,
		authService:  authService,
	}
}

// Create creates a new staff member
func (s *StaffService) Create(ctx context.Context, req *domain.CreateStaffRequest) (*domain.Staff, error) {
	// Check if hospital exists by code
	hospital, err := s.hospitalRepo.FindByCode(ctx, req.HospitalCode)
	if err != nil {
		return nil, err
	}
	if hospital == nil {
		return nil, ErrHospitalNotFound
	}

	// Set the hospital ID from the found hospital
	req.HospitalID = hospital.ID

	// Check if username already exists
	exists, err := s.staffRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUsernameExists
	}

	// Hash password
	passwordHash, err := s.authService.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create staff
	staff := &domain.Staff{
		HospitalID:   req.HospitalID,
		Username:     req.Username,
		PasswordHash: passwordHash,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		Role:         req.Role,
		IsActive:     true,
		Hospital:     hospital,
	}

	if err := s.staffRepo.Create(ctx, staff); err != nil {
		return nil, err
	}

	return staff, nil
}

// Login authenticates a staff member and returns a JWT token
func (s *StaffService) Login(ctx context.Context, req *domain.LoginRequest) (*LoginResult, error) {
	// Check if hospital exists by code
	hospital, err := s.hospitalRepo.FindByCode(ctx, req.HospitalCode)
	if err != nil {
		return nil, err
	}
	if hospital == nil {
		return nil, ErrHospitalNotFound
	}

	// Set the hospital ID from the found hospital
	req.HospitalID = hospital.ID

	// Find staff by username
	staff, err := s.staffRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if staff == nil {
		return nil, ErrInvalidCredentials
	}

	// Verify password
	if !s.authService.VerifyPassword(req.Password, staff.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Check if staff is active
	if !staff.IsActive {
		return nil, ErrAccountInactive
	}

	// Check if staff belongs to the specified hospital
	if staff.HospitalID != req.HospitalID {
		return nil, ErrHospitalMismatch
	}

	// Generate JWT token
	token, expiresAt, err := s.authService.GenerateToken(staff.ID, staff.HospitalID, staff.Username)
	if err != nil {
		return nil, err
	}

	// Update last login
	_ = s.staffRepo.UpdateLastLogin(ctx, staff.ID)

	return &LoginResult{
		Token:     token,
		ExpiresAt: expiresAt,
		Staff:     staff,
	}, nil
}
