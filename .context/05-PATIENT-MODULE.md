# Phase 5: Patient Module (Search)

## 🎯 Goal
สร้าง Patient Search API ที่:
1. ค้นหาจาก local database (cached patients)
2. ค้นหาจาก External HIS API (Hospital A)
3. Staff ค้นหาได้เฉพาะผู้ป่วยใน hospital เดียวกัน

## 📋 API to Implement

### API 5.1: Patient Search
```
GET /api/patient/search

Headers:
Authorization: Bearer <jwt_token>

Query Parameters (all optional):
- national_id: string
- passport_id: string
- first_name: string
- middle_name: string
- last_name: string
- date_of_birth: string (YYYY-MM-DD)
- phone_number: string
- email: string

Response (200 OK):
{
    "success": true,
    "data": {
        "patients": [
            {
                "id": "uuid",
                "patient_hn": "HN001234",
                "national_id": "1234567890123",
                "passport_id": null,
                "first_name_th": "สมชาย",
                "middle_name_th": null,
                "last_name_th": "ใจดี",
                "first_name_en": "Somchai",
                "middle_name_en": null,
                "last_name_en": "Jaidee",
                "date_of_birth": "1990-01-15",
                "gender": "M",
                "phone_number": "0812345678",
                "email": "somchai@email.com"
            }
        ],
        "total": 1,
        "source": "local"  // or "external"
    }
}

Error Response (401 Unauthorized):
{
    "success": false,
    "error": {
        "code": "UNAUTHORIZED",
        "message": "Invalid or expired token"
    }
}
```

## 🏗️ Search Flow

```
┌─────────────────┐
│  Search Request │
│  (with JWT)     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Auth Middleware│──── Invalid Token ──▶ 401 Unauthorized
│  Extract Claims │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ PatientHandler  │
│ Parse Params    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ PatientService  │
│                 │
│ 1. Search Local │◀──── hospital_id from JWT
│    Database     │      (Staff can only see
│                 │       same hospital patients)
│ 2. If not found │
│    & has ID     │
│    ↓            │
│ 3. Search       │
│    External HIS │
│                 │
│ 4. Cache result │
│    to local DB  │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Return Results  │
└─────────────────┘
```

## 📁 Files to Create

```
internal/
├── domain/
│   └── patient.go            # Patient entity & search criteria
├── repository/
│   └── postgres/
│       └── patient_repo.go   # Patient repository
├── service/
│   └── patient_service.go    # Patient business logic
├── handler/
│   └── patient_handler.go    # HTTP handlers
└── external/
    └── his_client.go         # External HIS API client
```

## 🤖 AI Prompt

```
สร้าง Patient Search Module สำหรับ Hospital Middleware:

API: GET /api/patient/search
- ต้อง login (JWT required)
- Query params: national_id, passport_id, first_name, middle_name, 
  last_name, date_of_birth, phone_number, email (all optional)
- Staff ค้นหาได้เฉพาะผู้ป่วยใน hospital เดียวกัน

Search Logic:
1. ค้นหาจาก local database ก่อน (filter by hospital_id)
2. ถ้าไม่พบ และมี national_id หรือ passport_id
   → เรียก External HIS API
3. ถ้าพบจาก HIS → cache ลง local database

External HIS API (Hospital A):
- GET https://hospital-a.api.co.th/patient/search/{id}
- id = national_id or passport_id
- Response: patient object

Files to create:
1. internal/domain/patient.go - Patient entity, SearchCriteria
2. internal/repository/postgres/patient_repo.go - Patient repository
3. internal/service/patient_service.go - Search logic
4. internal/handler/patient_handler.go - HTTP handler
5. internal/external/his_client.go - HIS API client

Requirements:
- Use hospital_id from JWT claims to filter results
- Partial name matching (ILIKE for Thai/English)
- Date format: YYYY-MM-DD
- Handle external API errors gracefully
- Mock HIS API for development (since real API doesn't exist)
```

## 📝 Code Examples

### Domain Entity
```go
// internal/domain/patient.go
package domain

import "time"

type Patient struct {
    ID           string     `json:"id"`
    HospitalID   string     `json:"hospital_id"`
    PatientHN    string     `json:"patient_hn"`
    NationalID   *string    `json:"national_id,omitempty"`
    PassportID   *string    `json:"passport_id,omitempty"`
    FirstNameTH  *string    `json:"first_name_th,omitempty"`
    MiddleNameTH *string    `json:"middle_name_th,omitempty"`
    LastNameTH   *string    `json:"last_name_th,omitempty"`
    FirstNameEN  *string    `json:"first_name_en,omitempty"`
    MiddleNameEN *string    `json:"middle_name_en,omitempty"`
    LastNameEN   *string    `json:"last_name_en,omitempty"`
    DateOfBirth  *time.Time `json:"date_of_birth,omitempty"`
    Gender       *string    `json:"gender,omitempty"`
    PhoneNumber  *string    `json:"phone_number,omitempty"`
    Email        *string    `json:"email,omitempty"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
    SyncedAt     *time.Time `json:"synced_at,omitempty"`
}

type PatientSearchCriteria struct {
    HospitalID  string  // Required (from JWT)
    NationalID  *string
    PassportID  *string
    FirstName   *string
    MiddleName  *string
    LastName    *string
    DateOfBirth *string
    PhoneNumber *string
    Email       *string
}
```

### Repository Interface
```go
// Add to internal/repository/interfaces.go
type PatientRepository interface {
    Search(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error)
    Create(ctx context.Context, patient *domain.Patient) error
    Update(ctx context.Context, patient *domain.Patient) error
    FindByHNAndHospital(ctx context.Context, hn, hospitalID string) (*domain.Patient, error)
}
```

### HIS Client Interface
```go
// internal/external/his_client.go
package external

import (
    "context"
    "github.com/yourusername/agnos-hospital/internal/domain"
)

type HISClient interface {
    SearchPatient(ctx context.Context, hospitalCode, id string) (*domain.Patient, error)
}

// Mock implementation for development
type MockHISClient struct{}

func (m *MockHISClient) SearchPatient(ctx context.Context, hospitalCode, id string) (*domain.Patient, error) {
    // Return mock data for testing
    // In production, implement actual HTTP client
}
```

### Search Service
```go
// internal/service/patient_service.go
type PatientService struct {
    patientRepo repository.PatientRepository
    hospitalRepo repository.HospitalRepository
    hisClient   external.HISClient
}

func (s *PatientService) Search(ctx context.Context, criteria *domain.PatientSearchCriteria) (*SearchResult, error) {
    // 1. Search local database
    patients, err := s.patientRepo.Search(ctx, criteria)
    if err != nil {
        return nil, err
    }
    
    if len(patients) > 0 {
        return &SearchResult{Patients: patients, Source: "local"}, nil
    }
    
    // 2. If no results and has ID, try external HIS
    if criteria.NationalID != nil || criteria.PassportID != nil {
        return s.searchExternal(ctx, criteria)
    }
    
    return &SearchResult{Patients: []domain.Patient{}, Source: "local"}, nil
}
```

## ✅ Acceptance Criteria

1. GET /api/patient/search ต้อง login (401 without token)
2. Staff ค้นหาเห็นเฉพาะผู้ป่วยใน hospital ตัวเอง
3. Search by national_id/passport_id ทำงานได้
4. Search by name (partial match) ทำงานได้
5. Search by date_of_birth ทำงานได้
6. Search by phone/email ทำงานได้
7. Empty result return empty array (not error)
8. External HIS integration (mock for dev)
