package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agnos-hospital/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

func TestValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		payload        interface{}
		expectedStatus int
		expectedFields []string // Fields that should have errors
	}{
		{
			name: "Invalid username - too short",
			payload: map[string]interface{}{
				"hospital_code": "H001",
				"username":      "ab", // min=3
				"password":      "password123",
				"role":          "admin",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"Username"},
		},
		{
			name: "Invalid username - not alphanum",
			payload: map[string]interface{}{
				"hospital_code": "H001",
				"username":      "test@user", // alphanum only
				"password":      "password123",
				"role":          "admin",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"Username"},
		},
		{
			name: "Invalid password - too short",
			payload: map[string]interface{}{
				"hospital_code": "H001",
				"username":      "testuser",
				"password":      "12345", // min=6
				"role":          "admin",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"Password"},
		},
		{
			name: "Invalid role - not in enum",
			payload: map[string]interface{}{
				"hospital_code": "H001",
				"username":      "testuser",
				"password":      "password123",
				"role":          "hacker", // oneof=admin doctor nurse staff
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"Role"},
		},
		{
			name: "Invalid email format",
			payload: map[string]interface{}{
				"hospital_code": "H001",
				"username":      "testuser",
				"password":      "password123",
				"role":          "admin",
				"email":         "not-an-email",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"Email"},
		},
		{
			name: "Multiple validation errors",
			payload: map[string]interface{}{
				"hospital_code": "H",
				"username":      "ab",
				"password":      "123",
				"role":          "hacker",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"HospitalCode", "Username", "Password", "Role"},
		},
		{
			name: "Valid request",
			payload: map[string]interface{}{
				"hospital_code": "H001",
				"username":      "testuser",
				"password":      "password123",
				"role":          "admin",
			},
			expectedStatus: http.StatusOK, // Will fail in handler due to no service, but validation passes
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			router := gin.New()
			router.POST("/test", func(c *gin.Context) {
				var req domain.CreateStaffRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					ValidationError(c, err)
					return
				}
				c.JSON(http.StatusOK, gin.H{"success": true})
			})

			// Create request
			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// Assert error fields (only for validation errors)
			if tt.expectedStatus == http.StatusBadRequest {
				var response Response
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}

				if response.Success {
					t.Error("Expected success=false for validation error")
				}

				if response.Error == nil {
					t.Fatal("Expected error object in response")
				}

				if response.Error.Code != ErrCodeValidation {
					t.Errorf("Expected error code %s, got %s", ErrCodeValidation, response.Error.Code)
				}

				// Check that expected fields have errors
				for _, field := range tt.expectedFields {
					if _, exists := response.Error.Fields[field]; !exists {
						t.Errorf("Expected validation error for field %s, but not found. Fields: %v",
							field, response.Error.Fields)
					}
				}
			}
		})
	}
}

func TestPatientSearchValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		payload        interface{}
		expectedStatus int
		expectedFields []string
	}{
		{
			name: "Invalid national_id - not 13 digits",
			payload: map[string]interface{}{
				"national_id": "12345", // len=13
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"NationalID"},
		},
		{
			name: "Invalid national_id - not numeric",
			payload: map[string]interface{}{
				"national_id": "123456789012A", // numeric
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"NationalID"},
		},
		{
			name: "Invalid passport - too short",
			payload: map[string]interface{}{
				"passport_id": "ABC", // min=6
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"PassportID"},
		},
		{
			name: "Invalid date format",
			payload: map[string]interface{}{
				"date_of_birth": "12/31/2000", // datetime=2006-01-02
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"DateOfBirth"},
		},
		{
			name: "Invalid email",
			payload: map[string]interface{}{
				"email": "not-email",
			},
			expectedStatus: http.StatusBadRequest,
			expectedFields: []string{"Email"},
		},
		{
			name: "Valid national_id",
			payload: map[string]interface{}{
				"national_id": "1234567890123",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Valid passport",
			payload: map[string]interface{}{
				"passport_id": "AB123456",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Valid date",
			payload: map[string]interface{}{
				"date_of_birth": "2000-12-31",
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.POST("/test", func(c *gin.Context) {
				var req domain.PatientSearchCriteria
				if err := c.ShouldBindJSON(&req); err != nil {
					ValidationError(c, err)
					return
				}
				c.JSON(http.StatusOK, gin.H{"success": true})
			})

			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d. Response: %s",
					tt.expectedStatus, w.Code, w.Body.String())
			}

			if tt.expectedStatus == http.StatusBadRequest {
				var response Response
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}

				for _, field := range tt.expectedFields {
					if _, exists := response.Error.Fields[field]; !exists {
						t.Errorf("Expected validation error for field %s. Fields: %v",
							field, response.Error.Fields)
					}
				}
			}
		})
	}
}
