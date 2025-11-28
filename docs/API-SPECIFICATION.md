# API Specification

## Base URL

### Development
```
http://localhost/api/v1
```

### Production
```
https://your-domain.com/api/v1
```

---

## Response Format

All API responses follow this standard format:

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response data here
  }
}
```

### Error Response
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message"
  }
}
```

---

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_ERROR` | 400 | Invalid request data |
| `INVALID_CREDENTIALS` | 401 | Wrong username/password |
| `HOSPITAL_MISMATCH` | 401 | Staff not assigned to this hospital |
| `ACCOUNT_INACTIVE` | 401 | Account is disabled |
| `UNAUTHORIZED` | 401 | Missing or invalid JWT token |
| `DUPLICATE_USER` | 400 | Username already exists |
| `INVALID_HOSPITAL` | 400 | Hospital not found |
| `INTERNAL_ERROR` | 500 | Server error |

---

## Authentication

The API uses **JWT (JSON Web Token)** for authentication.

### Flow
1. Login via `/staff/login` to get a token
2. Include token in subsequent requests:
   ```
   Authorization: Bearer {token}
   ```
3. Token expires in 24 hours (configurable)

---

## Endpoints

### 1. Health Check

Check API server status.

**Endpoint:** `GET /health`

**Auth Required:** No

**Request:**
```bash
curl http://localhost/health
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "status": "ok",
    "timestamp": "2025-11-28T10:30:00Z"
  }
}
```

---

### 2. List Hospitals

Get list of all active hospitals.

**Endpoint:** `GET /api/v1/hospital/list`

**Auth Required:** No

**Request:**
```bash
curl http://localhost/api/v1/hospital/list
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Hospitals retrieved successfully",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "code": "HOSP_A",
      "name_th": "โรงพยาบาล A",
      "name_en": "Hospital A",
      "is_active": true,
      "created_at": "2025-11-27T10:00:00Z",
      "updated_at": "2025-11-27T10:00:00Z"
    },
    {
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "code": "HOSP_B",
      "name_th": "โรงพยาบาล B",
      "name_en": "Hospital B",
      "is_active": true,
      "created_at": "2025-11-27T10:00:00Z",
      "updated_at": "2025-11-27T10:00:00Z"
    }
  ]
}
```

---

### 3. Staff Registration

Create a new staff account.

**Endpoint:** `POST /api/v1/staff/create`

**Auth Required:** No

**Request Body:**
```json
{
  "hospital_code": "HOSP_A",
  "username": "john_doe",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "role": "staff"
}
```

**Field Validations:**
| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `hospital_code` | string | Yes | Must exist in database |
| `username` | string | Yes | Min 3 characters, unique |
| `password` | string | Yes | Min 6 characters |
| `first_name` | string | No | - |
| `last_name` | string | No | - |
| `email` | string | No | Valid email format |
| `role` | string | Yes | `staff`, `admin`, or `doctor` |

**Request Example:**
```bash
curl -X POST http://localhost/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "hospital_code": "HOSP_A",
    "username": "testuser",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "email": "test@example.com",
    "role": "staff"
  }'
```

**Response:** `201 Created`
```json
{
  "success": true,
  "message": "Staff created successfully",
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "username": "testuser",
    "hospital": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "code": "HOSP_A",
      "name_th": "โรงพยาบาล A",
      "name_en": "Hospital A"
    },
    "created_at": "2025-11-28T10:30:00Z"
  }
}
```

**Error Responses:**

`400 Bad Request` - Validation error:
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Key: 'CreateStaffRequest.Username' Error:Field validation for 'Username' failed on the 'min' tag"
  }
}
```

`400 Bad Request` - Duplicate username:
```json
{
  "success": false,
  "error": {
    "code": "DUPLICATE_USER",
    "message": "Username already exists"
  }
}
```

`400 Bad Request` - Invalid hospital:
```json
{
  "success": false,
  "error": {
    "code": "INVALID_HOSPITAL",
    "message": "Hospital not found"
  }
}
```

---

### 4. Staff Login

Authenticate and receive a JWT token.

**Endpoint:** `POST /api/v1/staff/login`

**Auth Required:** No

**Request Body:**
```json
{
  "username": "testuser",
  "password": "password123",
  "hospital_code": "HOSP_A"
}
```

**Field Validations:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `username` | string | Yes | Staff username |
| `password` | string | Yes | Staff password |
| `hospital_code` | string | Yes | Hospital code (e.g., HOSP_A) |

**Request Example:**
```bash
curl -X POST http://localhost/api/v1/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123",
    "hospital_code": "HOSP_A"
  }'
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2025-11-29T10:30:00Z",
    "staff": {
      "id": "660e8400-e29b-41d4-a716-446655440000",
      "username": "testuser",
      "hospital": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "code": "HOSP_A",
        "name_th": "โรงพยาบาล A",
        "name_en": "Hospital A"
      }
    }
  }
}
```

**JWT Payload:**
```json
{
  "user_id": "660e8400-e29b-41d4-a716-446655440000",
  "username": "testuser",
  "hospital_id": "550e8400-e29b-41d4-a716-446655440000",
  "role": "staff",
  "exp": 1732877400,
  "iat": 1732791000
}
```

**Error Responses:**

`401 Unauthorized` - Invalid credentials:
```json
{
  "success": false,
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "Invalid username or password"
  }
}
```

`401 Unauthorized` - Hospital mismatch:
```json
{
  "success": false,
  "error": {
    "code": "HOSPITAL_MISMATCH",
    "message": "Staff not assigned to this hospital"
  }
}
```

`401 Unauthorized` - Account inactive:
```json
{
  "success": false,
  "error": {
    "code": "ACCOUNT_INACTIVE",
    "message": "Account is inactive"
  }
}
```

---

### 5. Patient Search

Search for patients in the hospital system.

**Endpoint:** `GET /api/v1/patient/search`

**Auth Required:** Yes (JWT token in header)

**Query Parameters:**

At least **one** parameter is required:

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `national_id` | string | No | Thai national ID (13 digits) | `1234567890123` |
| `passport_id` | string | No | Passport number | `AB1234567` |
| `first_name` | string | No | First name (Thai or English) | `สมชาย` or `Somchai` |
| `middle_name` | string | No | Middle name (Thai or English) | - |
| `last_name` | string | No | Last name (Thai or English) | `ใจดี` or `Jaidee` |
| `date_of_birth` | string | No | Birth date (YYYY-MM-DD) | `1990-01-15` |
| `phone_number` | string | No | Phone number | `0812345678` |
| `email` | string | No | Email address | `somchai@example.com` |

**Search Logic:**
- Hospital ID is automatically extracted from JWT token
- Search uses **ILIKE** (case-insensitive)
- Multiple criteria are combined with **AND**
- Results are limited to the authenticated staff's hospital

**Request Example:**
```bash
# Search by national ID
curl -X GET "http://localhost/api/v1/patient/search?national_id=1234567890123" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# Search by name
curl -X GET "http://localhost/api/v1/patient/search?first_name=สมชาย&last_name=ใจดี" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# Search by phone
curl -X GET "http://localhost/api/v1/patient/search?phone_number=0812345678" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# Multiple criteria
curl -X GET "http://localhost/api/v1/patient/search?first_name=สมชาย&date_of_birth=1990-01-15" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Response:** `200 OK`
```json
{
  "success": true,
  "message": "Patient search completed",
  "data": {
    "total": 1,
    "source": "database",
    "patients": [
      {
        "id": "770e8400-e29b-41d4-a716-446655440000",
        "hospital_id": "550e8400-e29b-41d4-a716-446655440000",
        "patient_hn": "HN001234",
        "national_id": "1234567890123",
        "passport_id": null,
        "first_name_th": "สมชาย",
        "middle_name_th": null,
        "last_name_th": "ใจดี",
        "first_name_en": "Somchai",
        "middle_name_en": null,
        "last_name_en": "Jaidee",
        "date_of_birth": "1990-01-15T00:00:00Z",
        "gender": "M",
        "phone_number": "0812345678",
        "email": "somchai@example.com",
        "created_at": "2025-11-27T10:00:00Z",
        "updated_at": "2025-11-27T10:00:00Z",
        "synced_at": null
      }
    ]
  }
}
```

**Response (No Results):** `200 OK`
```json
{
  "success": true,
  "message": "Patient search completed",
  "data": {
    "total": 0,
    "source": "database",
    "patients": []
  }
}
```

**Error Responses:**

`400 Bad Request` - No search criteria:
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "At least one search criterion must be provided"
  }
}
```

`401 Unauthorized` - Missing token:
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Authorization header required"
  }
}
```

`401 Unauthorized` - Invalid token:
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

---

## External HIS Integration

The system can fetch patient data from external Hospital Information Systems (HIS) if configured.

### Integration Flow

1. Search local database first
2. If no results and criteria has `national_id` or `passport_id`:
   - Call external HIS API
   - Sync results to local database
   - Return combined results

### HIS Client (`internal/external/his_client.go`)

```go
type HISClient interface {
    SearchPatient(ctx context.Context, criteria *domain.PatientSearchCriteria) ([]domain.Patient, error)
}
```

**Note:** Current implementation is a stub. In production, implement actual HTTP calls to HIS APIs.

---

## Rate Limiting (Production Only)

Production nginx configuration includes rate limiting:

| Endpoint | Limit | Burst |
|----------|-------|-------|
| `/api/v1/staff/login` | 5 req/min | 10 |
| `/api/v1/*` | 10 req/sec | 20 |

Exceeded requests return `429 Too Many Requests`.

---

## CORS Configuration

CORS is enabled for all origins in development:

```go
// Development
AllowOrigins: []string{"*"}

// Production (customize in nginx)
AllowOrigins: []string{"https://your-domain.com"}
```

**Allowed Methods:** `GET`, `POST`, `PUT`, `DELETE`, `OPTIONS`

**Allowed Headers:** `Origin`, `Content-Type`, `Accept`, `Authorization`

---

## API Client Examples

### JavaScript/TypeScript (Axios)

```typescript
import axios from 'axios';

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add JWT token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Login
const login = async (username: string, password: string, hospital_code: string) => {
  const response = await api.post('/staff/login', {
    username,
    password,
    hospital_code,
  });
  return response.data;
};

// Search patients
const searchPatients = async (criteria: PatientSearchCriteria) => {
  const response = await api.get('/patient/search', {
    params: criteria,
  });
  return response.data;
};
```

### cURL Examples

**Login:**
```bash
TOKEN=$(curl -s -X POST http://localhost/api/v1/staff/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123","hospital_code":"HOSP_A"}' \
  | jq -r '.data.token')
```

**Search with token:**
```bash
curl -X GET "http://localhost/api/v1/patient/search?national_id=1234567890123" \
  -H "Authorization: Bearer $TOKEN"
```

### Python (Requests)

```python
import requests

BASE_URL = "http://localhost/api/v1"

# Login
def login(username, password, hospital_code):
    response = requests.post(
        f"{BASE_URL}/staff/login",
        json={
            "username": username,
            "password": password,
            "hospital_code": hospital_code
        }
    )
    return response.json()["data"]["token"]

# Search patients
def search_patients(token, **criteria):
    headers = {"Authorization": f"Bearer {token}"}
    response = requests.get(
        f"{BASE_URL}/patient/search",
        params=criteria,
        headers=headers
    )
    return response.json()

# Usage
token = login("testuser", "password123", "HOSP_A")
results = search_patients(token, national_id="1234567890123")
print(results)
```

---

## Testing API Endpoints

### Using Postman

1. Import this collection:
```json
{
  "info": {
    "name": "Agnos HMS API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Login",
      "request": {
        "method": "POST",
        "url": "{{base_url}}/staff/login",
        "body": {
          "mode": "raw",
          "raw": "{\"username\":\"testuser\",\"password\":\"password123\",\"hospital_code\":\"HOSP_A\"}"
        }
      }
    }
  ],
  "variable": [
    {
      "key": "base_url",
      "value": "http://localhost/api/v1"
    }
  ]
}
```

2. Set environment variable `token` from login response
3. Use `{{token}}` in Authorization header

### Using HTTPie

```bash
# Login
http POST localhost/api/v1/staff/login \
  username=testuser \
  password=password123 \
  hospital_code=HOSP_A

# Search (with token)
http GET localhost/api/v1/patient/search \
  national_id==1234567890123 \
  "Authorization:Bearer {token}"
```

---

## API Changelog

### v1.0.0 (2025-11-27)
- Initial release
- Staff registration and login
- Hospital listing
- Patient search with multiple criteria
- JWT authentication
- External HIS integration (stub)

---

## Future Enhancements

- [ ] Pagination for patient search results
- [ ] Advanced filtering (date ranges, fuzzy search)
- [ ] Patient creation/update endpoints
- [ ] Admin endpoints (manage hospitals, staff)
- [ ] Audit logging
- [ ] GraphQL API option
- [ ] WebSocket for real-time updates
