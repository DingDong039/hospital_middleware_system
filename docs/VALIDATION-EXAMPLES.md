# Validation Examples

ตัวอย่างการใช้งาน validator ในโปรเจค Hospital Middleware System

## 📝 ตัวอย่าง Request/Response

### 1. Staff Login - Success ✅

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "mypassword123",
    "hospital_code": "H001"
  }'
```

**Response:** (200 OK)
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "staff": {
      "id": "uuid-here",
      "username": "john_doe",
      "hospital_id": "uuid-here",
      "role": "doctor"
    }
  }
}
```

---

### 2. Staff Login - Validation Errors ❌

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ab",
    "password": "123",
    "hospital_code": "H"
  }'
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "Username": "Minimum length is 3",
      "Password": "Minimum length is 6",
      "HospitalCode": "Minimum length is 2"
    }
  }
}
```

---

### 3. Create Staff - Success ✅

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "hospital_code": "H001",
    "username": "jane_smith",
    "password": "SecurePass123",
    "first_name": "Jane",
    "last_name": "Smith",
    "email": "jane@hospital.com",
    "role": "nurse"
  }'
```

**Response:** (201 Created)
```json
{
  "success": true,
  "message": "Staff created successfully",
  "data": {
    "id": "uuid-here",
    "username": "jane_smith",
    "hospital": {
      "id": "uuid-here",
      "code": "H001",
      "name_th": "โรงพยาบาล A",
      "name_en": "Hospital A"
    },
    "created_at": "2025-11-29T12:00:00Z"
  }
}
```

---

### 4. Create Staff - Invalid Role ❌

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "hospital_code": "H001",
    "username": "hacker123",
    "password": "password",
    "role": "superadmin"
  }'
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "Role": "Must be one of: admin doctor nurse staff"
    }
  }
}
```

---

### 5. Create Staff - Invalid Username (Special Characters) ❌

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "hospital_code": "H001",
    "username": "test@user",
    "password": "password123",
    "role": "admin"
  }'
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "Username": "Only alphanumeric characters are allowed"
    }
  }
}
```

---

### 6. Create Staff - Invalid Email ❌

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "hospital_code": "H001",
    "username": "testuser",
    "password": "password123",
    "email": "not-an-email",
    "role": "admin"
  }'
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "Email": "Invalid email format"
    }
  }
}
```

---

### 7. Patient Search - Thai National ID Success ✅

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/patient/search?national_id=1234567890123" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** (200 OK)
```json
{
  "success": true,
  "message": "Search completed",
  "data": {
    "patients": [
      {
        "id": "uuid",
        "patient_hn": "HN001234",
        "national_id": "1234567890123",
        "first_name_th": "สมชาย",
        "last_name_th": "ใจดี",
        "date_of_birth": "1990-01-15T00:00:00Z"
      }
    ],
    "count": 1
  }
}
```

---

### 8. Patient Search - Invalid National ID ❌

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/patient/search?national_id=123" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "NationalID": "Length must be 13"
    }
  }
}
```

---

### 9. Patient Search - Invalid National ID (Non-Numeric) ❌

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/patient/search?national_id=123456789012A" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "NationalID": "Only numeric characters are allowed"
    }
  }
}
```

---

### 10. Patient Search - Invalid Date Format ❌

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/patient/search?date_of_birth=01/15/1990" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "DateOfBirth": "Invalid date format, expected 2006-01-02"
    }
  }
}
```

---

### 11. Patient Search - Valid Date Format ✅

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/patient/search?date_of_birth=1990-01-15" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** (200 OK)
```json
{
  "success": true,
  "message": "Search completed",
  "data": {
    "patients": [...],
    "count": 5
  }
}
```

---

### 12. Patient Search - No Criteria ❌

**Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/patient/search" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** (400 Bad Request)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "At least one search criterion must be provided"
  }
}
```

---

## 🔍 ทดสอบด้วย Postman

### Import Collection

สร้าง Postman Collection ด้วย requests ข้างต้น:

1. **Environment Variables:**
   - `base_url`: `http://localhost:8080`
   - `token`: JWT token from login

2. **Test Scripts:**
   ```javascript
   // Save token after login
   pm.test("Save token", function () {
       var jsonData = pm.response.json();
       if (jsonData.data && jsonData.data.token) {
           pm.environment.set("token", jsonData.data.token);
       }
   });

   // Validate error structure
   pm.test("Validation error has correct structure", function () {
       var jsonData = pm.response.json();
       pm.expect(jsonData.success).to.be.false;
       pm.expect(jsonData.error).to.have.property('code');
       pm.expect(jsonData.error).to.have.property('message');
       pm.expect(jsonData.error).to.have.property('fields');
   });
   ```

---

## 🧪 Test Cases Summary

| Endpoint | Test Case | Expected Result |
|----------|-----------|-----------------|
| POST /staff/login | Valid credentials | 200 + JWT token |
| POST /staff/login | Username < 3 chars | 400 + field error |
| POST /staff/login | Password < 6 chars | 400 + field error |
| POST /staff/create | Valid data | 201 + staff object |
| POST /staff/create | Invalid role | 400 + enum error |
| POST /staff/create | Non-alphanum username | 400 + format error |
| POST /staff/create | Invalid email | 400 + email error |
| GET /patient/search | Valid national_id (13 digits) | 200 + patients |
| GET /patient/search | Invalid national_id length | 400 + length error |
| GET /patient/search | Non-numeric national_id | 400 + format error |
| GET /patient/search | Invalid date format | 400 + datetime error |
| GET /patient/search | No criteria | 400 + custom error |

---

## 📊 Validation Rules Summary

### LoginRequest
```
username:     required, min=3, max=50
password:     required, min=6, max=100
hospital_code: required, min=2, max=10
```

### CreateStaffRequest
```
hospital_code: required, min=2, max=10
username:     required, min=3, max=50, alphanum
password:     required, min=6, max=100
first_name:   optional, min=2, max=100
last_name:    optional, min=2, max=100
email:        optional, email format
role:         required, enum(admin|doctor|nurse|staff)
```

### PatientSearchCriteria
```
national_id:  optional, len=13, numeric
passport_id:  optional, min=6, max=20, alphanum
first_name:   optional, min=2, max=100
middle_name:  optional, min=2, max=100
last_name:    optional, min=2, max=100
date_of_birth: optional, datetime=2006-01-02
phone_number: optional, min=9, max=15
email:        optional, email format
```

---

## 🛡️ Security Benefits

Validation tags ช่วยป้องกัน:

1. **SQL Injection**: `alphanum` tag ป้องกัน special characters
2. **XSS**: Length limits + format validation
3. **DoS**: `max` tags ป้องกัน oversized inputs
4. **Data Integrity**: Format validation (email, datetime, numeric)
5. **Business Logic Errors**: Enum validation (role, status)

---

## 📚 เอกสารเพิ่มเติม

- [VALIDATOR-GUIDE.md](./VALIDATOR-GUIDE.md) - คู่มือการใช้งาน validator
- [API-SPECIFICATION.md](./API-SPECIFICATION.md) - API endpoints
- Code: `backend/internal/handler/response.go` - ValidationError implementation
- Tests: `backend/internal/handler/validation_test.go`
