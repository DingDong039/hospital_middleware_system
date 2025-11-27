# Phase 6: Unit Tests

## 🎯 Goal
สร้าง Unit Tests ครอบคลุมทุก API ทั้ง positive และ negative scenarios

## 📋 Test Structure

```
backend/
├── internal/
│   ├── service/
│   │   ├── staff_service.go
│   │   ├── staff_service_test.go      ← Unit tests
│   │   ├── patient_service.go
│   │   └── patient_service_test.go    ← Unit tests
│   ├── handler/
│   │   ├── staff_handler.go
│   │   ├── staff_handler_test.go      ← Integration tests
│   │   ├── patient_handler.go
│   │   └── patient_handler_test.go    ← Integration tests
│   └── repository/
│       └── postgres/
│           ├── staff_repo_test.go     ← Repository tests
│           └── patient_repo_test.go   ← Repository tests
└── mocks/
    ├── staff_repo_mock.go
    ├── patient_repo_mock.go
    └── his_client_mock.go
```

## 📝 Test Cases

### Staff Create Tests

| Test Case | Type | Expected |
|-----------|------|----------|
| Create staff with valid data | Positive | 201 Created |
| Create staff with duplicate username | Negative | 400 Bad Request |
| Create staff with invalid hospital | Negative | 400 Bad Request |
| Create staff with empty username | Negative | 400 Validation Error |
| Create staff with weak password | Negative | 400 Validation Error |

### Staff Login Tests

| Test Case | Type | Expected |
|-----------|------|----------|
| Login with valid credentials | Positive | 200 OK + JWT |
| Login with wrong password | Negative | 401 Unauthorized |
| Login with non-existent user | Negative | 401 Unauthorized |
| Login with wrong hospital | Negative | 401 Unauthorized |
| Login with inactive staff | Negative | 401 Unauthorized |

### Patient Search Tests

| Test Case | Type | Expected |
|-----------|------|----------|
| Search without auth | Negative | 401 Unauthorized |
| Search with expired token | Negative | 401 Unauthorized |
| Search by national_id (found) | Positive | 200 OK + results |
| Search by national_id (not found) | Positive | 200 OK + empty |
| Search by name (partial match) | Positive | 200 OK + results |
| Search by multiple criteria | Positive | 200 OK + results |
| Search patients from other hospital | Negative | 200 OK + empty |
| Search with invalid date format | Negative | 400 Bad Request |

## 🤖 AI Prompt

```
สร้าง Unit Tests สำหรับ Hospital Middleware:

Test Packages:
- github.com/stretchr/testify/assert
- github.com/stretchr/testify/mock
- github.com/stretchr/testify/suite
- github.com/golang/mock/gomock

Test Layers:
1. Service Layer Tests (unit tests with mocked repos)
2. Handler Layer Tests (HTTP tests with httptest)
3. Repository Layer Tests (with test database or mocks)

Test Cases ที่ต้องมี:

Staff Create:
- ✅ Valid data → 201
- ❌ Duplicate username → 400
- ❌ Invalid hospital → 400
- ❌ Empty username → 400
- ❌ Weak password → 400

Staff Login:
- ✅ Valid credentials → 200 + JWT
- ❌ Wrong password → 401
- ❌ Non-existent user → 401
- ❌ Wrong hospital → 401

Patient Search:
- ❌ No auth → 401
- ❌ Expired token → 401
- ✅ Search by national_id (found) → 200
- ✅ Search by national_id (not found) → 200 + empty
- ✅ Search by name → 200
- ✅ Multi-criteria search → 200
- ✅ Other hospital patients hidden → 200 + empty

Files to create:
1. mocks/repository_mocks.go - Mock implementations
2. internal/service/staff_service_test.go
3. internal/service/patient_service_test.go
4. internal/handler/staff_handler_test.go
5. internal/handler/patient_handler_test.go

Requirements:
- Table-driven tests
- Clear test names
- Setup/teardown functions
- Test coverage > 80%
```

## 📝 Code Examples

### Service Test with Mocks
```go
// internal/service/staff_service_test.go
package service

import (
    "context"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/yourusername/agnos-hospital/internal/domain"
    "github.com/yourusername/agnos-hospital/mocks"
)

func TestStaffService_Create(t *testing.T) {
    tests := []struct {
        name        string
        input       CreateStaffInput
        mockSetup   func(*mocks.MockStaffRepo, *mocks.MockHospitalRepo)
        wantErr     bool
        errContains string
    }{
        {
            name: "success - create staff",
            input: CreateStaffInput{
                Username:     "john.doe",
                Password:     "SecureP@ss123",
                HospitalCode: "HOSP_A",
            },
            mockSetup: func(staffRepo *mocks.MockStaffRepo, hospRepo *mocks.MockHospitalRepo) {
                hospRepo.On("FindByCode", mock.Anything, "HOSP_A").
                    Return(&domain.Hospital{ID: "hosp-1", Code: "HOSP_A"}, nil)
                staffRepo.On("FindByUsername", mock.Anything, "john.doe").
                    Return(nil, nil)
                staffRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Staff")).
                    Return(nil)
            },
            wantErr: false,
        },
        {
            name: "error - duplicate username",
            input: CreateStaffInput{
                Username:     "existing.user",
                Password:     "SecureP@ss123",
                HospitalCode: "HOSP_A",
            },
            mockSetup: func(staffRepo *mocks.MockStaffRepo, hospRepo *mocks.MockHospitalRepo) {
                hospRepo.On("FindByCode", mock.Anything, "HOSP_A").
                    Return(&domain.Hospital{ID: "hosp-1", Code: "HOSP_A"}, nil)
                staffRepo.On("FindByUsername", mock.Anything, "existing.user").
                    Return(&domain.Staff{ID: "existing-id"}, nil)
            },
            wantErr:     true,
            errContains: "username already exists",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            staffRepo := new(mocks.MockStaffRepo)
            hospRepo := new(mocks.MockHospitalRepo)
            authSvc := NewAuthService("test-secret", 24*time.Hour)
            
            tt.mockSetup(staffRepo, hospRepo)
            
            svc := NewStaffService(staffRepo, hospRepo, authSvc)
            _, err := svc.Create(context.Background(), tt.input)
            
            if tt.wantErr {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.errContains)
            } else {
                assert.NoError(t, err)
            }
            
            staffRepo.AssertExpectations(t)
            hospRepo.AssertExpectations(t)
        })
    }
}
```

### Handler Test with httptest
```go
// internal/handler/staff_handler_test.go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestStaffHandler_Create(t *testing.T) {
    gin.SetMode(gin.TestMode)
    
    tests := []struct {
        name       string
        body       map[string]interface{}
        wantStatus int
        wantBody   map[string]interface{}
    }{
        {
            name: "success",
            body: map[string]interface{}{
                "username":      "john.doe",
                "password":      "SecureP@ss123",
                "hospital_code": "HOSP_A",
            },
            wantStatus: http.StatusCreated,
        },
        {
            name: "validation error - empty username",
            body: map[string]interface{}{
                "username":      "",
                "password":      "SecureP@ss123",
                "hospital_code": "HOSP_A",
            },
            wantStatus: http.StatusBadRequest,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup
            router := setupTestRouter()
            
            bodyBytes, _ := json.Marshal(tt.body)
            req := httptest.NewRequest("POST", "/api/staff/create", bytes.NewBuffer(bodyBytes))
            req.Header.Set("Content-Type", "application/json")
            
            w := httptest.NewRecorder()
            router.ServeHTTP(w, req)
            
            assert.Equal(t, tt.wantStatus, w.Code)
        })
    }
}
```

## ✅ Acceptance Criteria

1. `go test ./...` runs all tests
2. Test coverage > 80%
3. All positive scenarios pass
4. All negative scenarios pass
5. Mocks properly isolate units
6. Tests are fast (< 5 seconds total)

## 🔧 Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific package tests
go test ./internal/service/...

# Run with verbose output
go test -v ./...
```
