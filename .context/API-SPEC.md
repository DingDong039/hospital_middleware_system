# API Specification - Hospital Middleware

## Base URL
```
Development: http://localhost/api
Production: https://api.hospital-middleware.com
```

## Authentication
All endpoints except `/staff/create` and `/staff/login` require JWT Bearer token.

```
Authorization: Bearer <jwt_token>
```

---

## Endpoints

### 1. Health Check

```
GET /health
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "status": "ok",
    "timestamp": "2024-01-01T00:00:00Z"
  }
}
```

---

### 2. Create Staff

```
POST /staff/create
```

**Request Body:**
```json
{
  "username": "john.doe",
  "password": "SecureP@ss123",
  "hospital_code": "HOSP_A"
}
```

**Validation Rules:**
| Field | Rules |
|-------|-------|
| username | required, min 3 chars, max 100 chars, alphanumeric + dots |
| password | required, min 8 chars, must contain uppercase, lowercase, number |
| hospital_code | required, must exist in hospitals table |

**Response 201 Created:**
```json
{
  "success": true,
  "message": "Staff created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "john.doe",
    "hospital": {
      "code": "HOSP_A",
      "name_en": "Hospital A",
      "name_th": "โรงพยาบาล A"
    },
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Invalid input data |
| 400 | DUPLICATE_USERNAME | Username already exists |
| 400 | INVALID_HOSPITAL | Hospital code not found |
| 500 | INTERNAL_ERROR | Server error |

```json
{
  "success": false,
  "error": {
    "code": "DUPLICATE_USERNAME",
    "message": "Username 'john.doe' already exists"
  }
}
```

---

### 3. Staff Login

```
POST /staff/login
```

**Request Body:**
```json
{
  "username": "john.doe",
  "password": "SecureP@ss123",
  "hospital_code": "HOSP_A"
}
```

**Response 200 OK:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-02T00:00:00Z",
    "staff": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "username": "john.doe",
      "hospital": {
        "code": "HOSP_A",
        "name_en": "Hospital A",
        "name_th": "โรงพยาบาล A"
      }
    }
  }
}
```

**JWT Token Payload:**
```json
{
  "staff_id": "550e8400-e29b-41d4-a716-446655440000",
  "hospital_id": "660e8400-e29b-41d4-a716-446655440001",
  "username": "john.doe",
  "exp": 1704153600,
  "iat": 1704067200
}
```

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Invalid input data |
| 401 | INVALID_CREDENTIALS | Wrong username or password |
| 401 | HOSPITAL_MISMATCH | Staff not assigned to this hospital |
| 401 | ACCOUNT_INACTIVE | Staff account is deactivated |

---

### 4. Patient Search

```
GET /patient/search
```

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Query Parameters (all optional):**

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| national_id | string | Thai national ID (13 digits) | 1234567890123 |
| passport_id | string | Passport number | AB1234567 |
| first_name | string | First name (TH or EN) | สมชาย, Somchai |
| middle_name | string | Middle name (TH or EN) | - |
| last_name | string | Last name (TH or EN) | ใจดี, Jaidee |
| date_of_birth | string | Date (YYYY-MM-DD) | 1990-01-15 |
| phone_number | string | Phone number | 0812345678 |
| email | string | Email address | test@email.com |

**Example Request:**
```
GET /patient/search?national_id=1234567890123&first_name=สมชาย
```

**Response 200 OK:**
```json
{
  "success": true,
  "data": {
    "patients": [
      {
        "id": "770e8400-e29b-41d4-a716-446655440002",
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
    "source": "local"
  }
}
```

**Search Logic:**
1. ค้นหาจาก local database โดย filter ด้วย hospital_id จาก JWT
2. Name search ใช้ partial match (ILIKE)
3. ถ้าไม่พบ และมี national_id หรือ passport_id → ค้นหาจาก External HIS API
4. ผลจาก HIS จะถูก cache ลง local database

**Error Responses:**

| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Invalid parameter format |
| 401 | UNAUTHORIZED | Missing or invalid token |
| 401 | TOKEN_EXPIRED | JWT token has expired |
| 500 | INTERNAL_ERROR | Server error |

---

## Common Response Structure

**Success Response:**
```json
{
  "success": true,
  "message": "Optional message",
  "data": { }
}
```

**Error Response:**
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable message"
  }
}
```

---

## Error Codes Reference

| Code | HTTP Status | Description |
|------|-------------|-------------|
| VALIDATION_ERROR | 400 | Request validation failed |
| DUPLICATE_USERNAME | 400 | Username already exists |
| INVALID_HOSPITAL | 400 | Hospital code not found |
| UNAUTHORIZED | 401 | Authentication required |
| INVALID_CREDENTIALS | 401 | Wrong username/password |
| TOKEN_EXPIRED | 401 | JWT token expired |
| HOSPITAL_MISMATCH | 401 | Staff not in this hospital |
| ACCOUNT_INACTIVE | 401 | Staff account disabled |
| NOT_FOUND | 404 | Resource not found |
| INTERNAL_ERROR | 500 | Internal server error |
| EXTERNAL_API_ERROR | 502 | External HIS API failed |

---

## Rate Limiting

| Endpoint | Limit |
|----------|-------|
| /staff/login | 5 requests/minute per IP |
| /patient/search | 60 requests/minute per user |

---

## CORS

Allowed origins:
- http://localhost:3000
- http://localhost:5173
- https://*.hospital-middleware.com
