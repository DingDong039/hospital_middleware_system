package domain

import "time"

// Staff represents a hospital staff member
type Staff struct {
	ID           string     `json:"id"`
	HospitalID   string     `json:"hospital_id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	FirstName    *string    `json:"first_name,omitempty"`
	LastName     *string    `json:"last_name,omitempty"`
	Email        *string    `json:"email,omitempty"`
	Role         string     `json:"role"`
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Joined data
	Hospital *Hospital `json:"hospital,omitempty"`
}

// LoginRequest represents staff login request
type LoginRequest struct {
	Username     string `json:"username" binding:"required" form:"username"`
	Password     string `json:"password" binding:"required" form:"password"`
	HospitalCode string `json:"hospital_code" binding:"required" form:"hospital_code"`

	// Internal field set after validation
	HospitalID string `json:"-"`
}

// CreateStaffRequest represents staff creation request
type CreateStaffRequest struct {
	HospitalCode string  `json:"hospital_code" binding:"required"`
	Username     string  `json:"username" binding:"required,min=3"`
	Password     string  `json:"password" binding:"required,min=6"`
	FirstName    *string `json:"first_name"`
	LastName     *string `json:"last_name"`
	Email        *string `json:"email"`
	Role         string  `json:"role" binding:"required"`

	// Internal field set after validation
	HospitalID string `json:"-"`
}

// LoginResponse represents staff login response
type LoginResponse struct {
	Token string `json:"token"`
	Staff Staff  `json:"staff"`
}
