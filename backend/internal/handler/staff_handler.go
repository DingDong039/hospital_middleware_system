package handler

import (
	"errors"
	"net/http"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// StaffHandler handles staff-related HTTP requests
type StaffHandler struct {
	staffService *service.StaffService
}

// NewStaffHandler creates a new StaffHandler
func NewStaffHandler(staffService *service.StaffService) *StaffHandler {
	return &StaffHandler{
		staffService: staffService,
	}
}

// Create handles POST /staff/create
func (h *StaffHandler) Create(c *gin.Context) {
	var req domain.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationError(c, err.Error())
		return
	}

	staff, err := h.staffService.Create(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUsernameExists):
			Error(c, http.StatusBadRequest, ErrCodeDuplicateUser, "Username already exists")
		case errors.Is(err, service.ErrHospitalNotFound):
			Error(c, http.StatusBadRequest, ErrCodeInvalidHospital, "Hospital not found")
		default:
			InternalError(c, "Failed to create staff")
		}
		return
	}

	// Build response (exclude sensitive data)
	response := gin.H{
		"id":       staff.ID,
		"username": staff.Username,
		"hospital": gin.H{
			"id":      staff.Hospital.ID,
			"code":    staff.Hospital.Code,
			"name_th": staff.Hospital.NameTH,
			"name_en": staff.Hospital.NameEN,
		},
		"created_at": staff.CreatedAt,
	}

	Success(c, http.StatusCreated, "Staff created successfully", response)
}

// Login handles POST /staff/login
func (h *StaffHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationError(c, err.Error())
		return
	}

	result, err := h.staffService.Login(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			Error(c, http.StatusUnauthorized, ErrCodeInvalidCreds, "Invalid username or password")
		case errors.Is(err, service.ErrHospitalMismatch):
			Error(c, http.StatusUnauthorized, ErrCodeHospitalMismatch, "Staff not assigned to this hospital")
		case errors.Is(err, service.ErrAccountInactive):
			Error(c, http.StatusUnauthorized, ErrCodeAccountInactive, "Account is inactive")
		default:
			InternalError(c, "Login failed")
		}
		return
	}

	// Build response
	response := gin.H{
		"token":      result.Token,
		"expires_at": result.ExpiresAt,
		"staff": gin.H{
			"id":       result.Staff.ID,
			"username": result.Staff.Username,
			"hospital": gin.H{
				"id":      result.Staff.Hospital.ID,
				"code":    result.Staff.Hospital.Code,
				"name_th": result.Staff.Hospital.NameTH,
				"name_en": result.Staff.Hospital.NameEN,
			},
		},
	}

	Success(c, http.StatusOK, "Login successful", response)
}
