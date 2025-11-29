package handler

import (
	"net/http"
	"time"

	"github.com/agnos-hospital/backend/internal/config"
	"github.com/agnos-hospital/backend/internal/external"
	"github.com/agnos-hospital/backend/internal/middleware"
	"github.com/agnos-hospital/backend/internal/repository/postgres"
	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Router holds all handlers and configuration for routing
type Router struct {
	HospitalHandler *HospitalHandler
	StaffHandler    *StaffHandler
	PatientHandler  *PatientHandler
	JWTSecret       string
}

// NewRouter initializes all dependencies and returns a Router instance
func NewRouter(db *pgxpool.Pool, cfg *config.Config) *Router {
	// Initialize repositories
	hospitalRepo := postgres.NewHospitalRepository(db)
	staffRepo := postgres.NewStaffRepository(db)
	patientRepo := postgres.NewPatientRepository(db)

	// Initialize external clients
	hisClient := external.NewRealHISClient()

	// Initialize services
	authService := service.NewAuthService(cfg.JWT.Secret, cfg.JWT.ExpiresIn)
	staffService := service.NewStaffService(staffRepo, hospitalRepo, authService)
	patientService := service.NewPatientService(patientRepo, hospitalRepo, hisClient)

	// Initialize handlers
	hospitalHandler := NewHospitalHandler(hospitalRepo)
	staffHandler := NewStaffHandler(staffService)
	patientHandler := NewPatientHandler(patientService)

	return &Router{
		HospitalHandler: hospitalHandler,
		StaffHandler:    staffHandler,
		PatientHandler:  patientHandler,
		JWTSecret:       cfg.JWT.Secret,
	}
}

// SetupRoutes configures and returns a new Gin router with all routes
func (r *Router) SetupRoutes() *gin.Engine {
	router := gin.Default()

	// Security headers middleware (must be before CORS)
	router.Use(middleware.SecurityHeaders())

	// CORS middleware
	router.Use(middleware.CORS())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"status":    "ok",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			},
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		v1.GET("/hospital/list", r.HospitalHandler.List)
		v1.POST("/staff/create", r.StaffHandler.Create)
		v1.POST("/staff/login", r.StaffHandler.Login)

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(r.JWTSecret))
		{
			protected.GET("/patient/search", r.PatientHandler.Search)
		}
	}

	return router
}
