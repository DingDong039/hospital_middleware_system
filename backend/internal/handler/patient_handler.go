package handler

import (
	"net/http"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// PatientHandler handles patient-related HTTP requests
type PatientHandler struct {
	patientService *service.PatientService
}

// NewPatientHandler creates a new PatientHandler
func NewPatientHandler(patientService *service.PatientService) *PatientHandler {
	return &PatientHandler{
		patientService: patientService,
	}
}

// Search handles GET /patient/search
func (h *PatientHandler) Search(c *gin.Context) {
	// Get hospital_id from JWT claims (set by auth middleware)
	hospitalID, exists := c.Get("hospital_id")
	if !exists {
		UnauthorizedError(c, "Hospital ID not found in token")
		return
	}

	// Build search criteria from query parameters
	criteria := &domain.PatientSearchCriteria{
		HospitalID: hospitalID.(string),
	}

	// Parse optional query parameters
	if v := c.Query("national_id"); v != "" {
		criteria.NationalID = &v
	}
	if v := c.Query("passport_id"); v != "" {
		criteria.PassportID = &v
	}
	if v := c.Query("first_name"); v != "" {
		criteria.FirstName = &v
	}
	if v := c.Query("middle_name"); v != "" {
		criteria.MiddleName = &v
	}
	if v := c.Query("last_name"); v != "" {
		criteria.LastName = &v
	}
	if v := c.Query("date_of_birth"); v != "" {
		criteria.DateOfBirth = &v
	}
	if v := c.Query("phone_number"); v != "" {
		criteria.PhoneNumber = &v
	}
	if v := c.Query("email"); v != "" {
		criteria.Email = &v
	}

	// Validate search criteria
	if criteria.IsEmpty() {
		Error(c, http.StatusBadRequest, ErrCodeValidation, "At least one search criterion must be provided")
		return
	}

	// Perform search
	result, err := h.patientService.Search(c.Request.Context(), criteria)
	if err != nil {
		InternalError(c, "Search failed")
		return
	}

	Success(c, http.StatusOK, "Patient search completed", gin.H{
		"total":    result.Total,
		"patients": result.Patients,
		"source":   result.Source,
	})
}
