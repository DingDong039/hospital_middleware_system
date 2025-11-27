package handler

import (
	"net/http"

	"github.com/agnos-hospital/backend/internal/repository"
	"github.com/gin-gonic/gin"
)

// HospitalHandler handles hospital-related HTTP requests
type HospitalHandler struct {
	hospitalRepo repository.HospitalRepository
}

// NewHospitalHandler creates a new HospitalHandler
func NewHospitalHandler(hospitalRepo repository.HospitalRepository) *HospitalHandler {
	return &HospitalHandler{
		hospitalRepo: hospitalRepo,
	}
}

// List handles GET /hospital/list
func (h *HospitalHandler) List(c *gin.Context) {
	hospitals, err := h.hospitalRepo.FindAll(c.Request.Context(), true)
	if err != nil {
		InternalError(c, "Failed to fetch hospitals")
		return
	}

	Success(c, http.StatusOK, "Hospitals retrieved successfully", hospitals)
}
