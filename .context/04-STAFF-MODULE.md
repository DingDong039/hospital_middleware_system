# Phase 4: Staff Module (Authentication)

## 🎯 Goal
สร้าง Staff CRUD และ Authentication system พร้อม JWT

## 📋 APIs to Implement

### API 4.1: Create Staff
```
POST /api/staff/create

Request Body:
{
    "username": "john.doe",
    "password": "SecureP@ss123",
    "hospital_code": "HOSP_A"
}

Response (201 Created):
{
    "success": true,
    "message": "Staff created successfully",
    "data": {
        "id": "uuid",
        "username": "john.doe",
        "hospital": {
            "code": "HOSP_A",
            "name_en": "Hospital A"
        },
        "created_at": "2024-01-01T00:00:00Z"
    }
}

Error Response (400 Bad Request):
{
    "success": false,
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Username already exists"
    }
}
```

### API 4.2: Staff Login
```
POST /api/staff/login

Request Body:
{
    "username": "john.doe",
    "password": "SecureP@ss123",
    "hospital_code": "HOSP_A"
}

Response (200 OK):
{
    "success": true,
    "message": "Login successful",
    "data": {
        "token": "eyJhbGciOiJIUzI1NiIs...",
        "expires_at": "2024-01-02T00:00:00Z",
        "staff": {
            "id": "uuid",
            "username": "john.doe",
            "hospital": {
                "code": "HOSP_A",
                "name_en": "Hospital A"
            }
        }
    }
}

Error Response (401 Unauthorized):
{
    "success": false,
    "error": {
        "code": "INVALID_CREDENTIALS",
        "message": "Invalid username or password"
    }
}
```

## 🏗️ Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│  StaffHandler   │────▶│  StaffService   │────▶│  StaffRepo      │
│  (HTTP Layer)   │     │  (Business)     │     │  (Data Access)  │
└─────────────────┘     └─────────────────┘     └─────────────────┘
                               │
                               ▼
                        ┌─────────────────┐
                        │  AuthService    │
                        │  (JWT, Hash)    │
                        └─────────────────┘
```

## 📁 Files to Create

```
internal/
├── domain/
│   └── staff.go              # Staff entity
├── repository/
│   ├── interfaces.go         # Repository interfaces
│   └── postgres/
│       ├── staff_repo.go     # Staff repository implementation
│       └── hospital_repo.go  # Hospital repository
├── service/
│   ├── staff_service.go      # Staff business logic
│   └── auth_service.go       # JWT & password utilities
├── handler/
│   └── staff_handler.go      # HTTP handlers
└── middleware/
    └── auth.go               # JWT middleware
```

## 🤖 AI Prompt

```
สร้าง Staff Module สำหรับ Hospital Middleware:

APIs:
1. POST /api/staff/create - สร้าง staff ใหม่
   - Input: username, password, hospital_code
   - Validate: username unique, password strength, hospital exists
   
2. POST /api/staff/login - login และรับ JWT token
   - Input: username, password, hospital_code
   - Validate: credentials, staff belongs to hospital
   - Return: JWT token with staff_id and hospital_id

Requirements:
- Password hashing with bcrypt
- JWT token generation (HS256)
- Input validation with go-playground/validator
- Proper error handling and response codes
- Staff can only login to their assigned hospital

Files to create:
1. internal/domain/staff.go - Staff entity
2. internal/repository/interfaces.go - Repository interfaces
3. internal/repository/postgres/staff_repo.go - Staff repository
4. internal/repository/postgres/hospital_repo.go - Hospital repository
5. internal/service/auth_service.go - JWT & password utilities
6. internal/service/staff_service.go - Staff business logic
7. internal/handler/staff_handler.go - HTTP handlers
8. internal/middleware/auth.go - JWT authentication middleware

Follow Clean Architecture:
- Domain layer: no external dependencies
- Repository layer: interface-based
- Service layer: business logic only
- Handler layer: HTTP handling only
```

## 📝 Code Examples

### Domain Entity
```go
// internal/domain/staff.go
package domain

import "time"

type Staff struct {
    ID           string    `json:"id"`
    HospitalID   string    `json:"hospital_id"`
    Username     string    `json:"username"`
    PasswordHash string    `json:"-"` // Never expose
    FirstName    string    `json:"first_name,omitempty"`
    LastName     string    `json:"last_name,omitempty"`
    Email        string    `json:"email,omitempty"`
    Role         string    `json:"role"`
    IsActive     bool      `json:"is_active"`
    LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type Hospital struct {
    ID          string `json:"id"`
    Code        string `json:"code"`
    NameTH      string `json:"name_th"`
    NameEN      string `json:"name_en"`
    APIEndpoint string `json:"-"`
    IsActive    bool   `json:"is_active"`
}
```

### Repository Interface
```go
// internal/repository/interfaces.go
package repository

import (
    "context"
    "github.com/yourusername/agnos-hospital/internal/domain"
)

type StaffRepository interface {
    Create(ctx context.Context, staff *domain.Staff) error
    FindByUsername(ctx context.Context, username string) (*domain.Staff, error)
    FindByID(ctx context.Context, id string) (*domain.Staff, error)
    UpdateLastLogin(ctx context.Context, id string) error
}

type HospitalRepository interface {
    FindByCode(ctx context.Context, code string) (*domain.Hospital, error)
    FindByID(ctx context.Context, id string) (*domain.Hospital, error)
}
```

### JWT Claims
```go
// internal/service/auth_service.go
type JWTClaims struct {
    StaffID    string `json:"staff_id"`
    HospitalID string `json:"hospital_id"`
    Username   string `json:"username"`
    jwt.RegisteredClaims
}
```

## ✅ Acceptance Criteria

1. POST /api/staff/create สร้าง staff ได้
2. POST /api/staff/login return JWT token ได้
3. Password ถูก hash ด้วย bcrypt
4. JWT token มี staff_id และ hospital_id
5. Duplicate username return 400 error
6. Invalid credentials return 401 error
7. Staff สามารถ login ได้เฉพาะ hospital ที่ตัวเองอยู่
