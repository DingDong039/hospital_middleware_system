package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestJWTAuth(t *testing.T) {
	secret := "test-secret"
	authService := service.NewAuthService(secret, 24*time.Hour)

	// Generate a valid token
	validToken, _, _ := authService.GenerateToken("staff-1", "hosp-1", "testuser")

	tests := []struct {
		name           string
		authHeader     string
		wantStatusCode int
		wantAbort      bool
	}{
		{
			name:           "Valid token",
			authHeader:     "Bearer " + validToken,
			wantStatusCode: http.StatusOK,
			wantAbort:      false,
		},
		{
			name:           "Missing authorization header",
			authHeader:     "",
			wantStatusCode: http.StatusUnauthorized,
			wantAbort:      true,
		},
		{
			name:           "Invalid authorization header format - no Bearer",
			authHeader:     validToken,
			wantStatusCode: http.StatusUnauthorized,
			wantAbort:      true,
		},
		{
			name:           "Invalid authorization header format - wrong prefix",
			authHeader:     "Basic " + validToken,
			wantStatusCode: http.StatusUnauthorized,
			wantAbort:      true,
		},
		{
			name:           "Invalid token",
			authHeader:     "Bearer invalid.token.here",
			wantStatusCode: http.StatusUnauthorized,
			wantAbort:      true,
		},
		{
			name:           "Malformed token",
			authHeader:     "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
			wantStatusCode: http.StatusUnauthorized,
			wantAbort:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupTestRouter()
			router.Use(JWTAuth(secret))
			router.GET("/protected", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatusCode {
				t.Errorf("Status code = %d, want %d", w.Code, tt.wantStatusCode)
			}
		})
	}
}

func TestJWTAuth_ContextValues(t *testing.T) {
	secret := "test-secret"
	authService := service.NewAuthService(secret, 24*time.Hour)

	staffID := "staff-123"
	hospitalID := "hosp-456"
	username := "testuser"

	validToken, _, _ := authService.GenerateToken(staffID, hospitalID, username)

	router := setupTestRouter()
	router.Use(JWTAuth(secret))
	router.GET("/protected", func(c *gin.Context) {
		// Verify context values are set
		ctxStaffID, exists := c.Get("staff_id")
		if !exists {
			t.Error("staff_id not found in context")
		}
		if ctxStaffID != staffID {
			t.Errorf("staff_id = %v, want %v", ctxStaffID, staffID)
		}

		ctxHospitalID, exists := c.Get("hospital_id")
		if !exists {
			t.Error("hospital_id not found in context")
		}
		if ctxHospitalID != hospitalID {
			t.Errorf("hospital_id = %v, want %v", ctxHospitalID, hospitalID)
		}

		ctxUsername, exists := c.Get("username")
		if !exists {
			t.Error("username not found in context")
		}
		if ctxUsername != username {
			t.Errorf("username = %v, want %v", ctxUsername, username)
		}

		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+validToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestJWTAuth_ExpiredToken(t *testing.T) {
	secret := "test-secret"
	// Create auth service with very short expiry
	authService := service.NewAuthService(secret, 1*time.Millisecond)

	// Generate token and wait for it to expire
	expiredToken, _, _ := authService.GenerateToken("staff-1", "hosp-1", "testuser")
	time.Sleep(10 * time.Millisecond) // Wait for token to expire

	router := setupTestRouter()
	router.Use(JWTAuth(secret))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+expiredToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestJWTAuth_WrongSecret(t *testing.T) {
	secret1 := "secret1"
	secret2 := "secret2"

	authService := service.NewAuthService(secret1, 24*time.Hour)
	token, _, _ := authService.GenerateToken("staff-1", "hosp-1", "testuser")

	// Use different secret in middleware
	router := setupTestRouter()
	router.Use(JWTAuth(secret2))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestJWTAuth_MultipleRequests(t *testing.T) {
	secret := "test-secret"
	authService := service.NewAuthService(secret, 24*time.Hour)

	token1, _, _ := authService.GenerateToken("staff-1", "hosp-1", "user1")
	token2, _, _ := authService.GenerateToken("staff-2", "hosp-2", "user2")

	router := setupTestRouter()
	router.Use(JWTAuth(secret))
	router.GET("/protected", func(c *gin.Context) {
		staffID, _ := c.Get("staff_id")
		c.JSON(http.StatusOK, gin.H{"staff_id": staffID})
	})

	// First request
	req1 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req1.Header.Set("Authorization", "Bearer "+token1)
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("Request 1: Status code = %d, want %d", w1.Code, http.StatusOK)
	}

	// Second request with different token
	req2 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req2.Header.Set("Authorization", "Bearer "+token2)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Request 2: Status code = %d, want %d", w2.Code, http.StatusOK)
	}
}

func TestJWTAuth_EmptyToken(t *testing.T) {
	secret := "test-secret"

	router := setupTestRouter()
	router.Use(JWTAuth(secret))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer ")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Status code = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}
