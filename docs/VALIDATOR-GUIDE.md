# Validator Guide

## Overview

โปรเจคนี้ใช้ **go-playground/validator/v10** สำหรับ validation ซึ่งมาพร้อมกับ Gin framework อยู่แล้ว

Validator จะทำงานอัตโนมัติผ่าน Gin's `ShouldBindJSON()` โดยอ่าน struct tags ที่ขึ้นต้นด้วย `binding:`

## การใช้งานพื้นฐาน

### 1. เพิ่ม Validation Tags ใน Domain Models

```go
type CreateStaffRequest struct {
    Username string `json:"username" binding:"required,min=3,max=50,alphanum"`
    Password string `json:"password" binding:"required,min=6,max=100"`
    Email    *string `json:"email" binding:"omitempty,email"`
    Role     string `json:"role" binding:"required,oneof=admin doctor nurse staff"`
}
```

### 2. Validate ใน Handler

```go
func (h *StaffHandler) Create(c *gin.Context) {
    var req domain.CreateStaffRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        ValidationError(c, err)  // จะ auto-format error messages
        return
    }

    // Business logic here...
}
```

### 3. Error Response Format

เมื่อ validation ล้มเหลว จะได้ response แบบนี้:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "Username": "Minimum length is 3",
      "Email": "Invalid email format",
      "Role": "Must be one of: admin doctor nurse staff"
    }
  }
}
```

## Validation Tags ที่ใช้ในโปรเจค

### Required Fields
```go
binding:"required"              // ต้องมีค่า (ไม่เป็น zero value)
binding:"required_if=Role admin" // required ถ้า Role เป็น admin
binding:"omitempty"             // ถ้าไม่มีค่าก็ไม่ validate (สำหรับ optional fields)
```

### String Length
```go
binding:"min=3"        // ความยาวขั้นต่ำ 3 ตัวอักษร
binding:"max=50"       // ความยาวสูงสุด 50 ตัวอักษร
binding:"len=13"       // ความยาวต้องเป็น 13 ตัวอักษรพอดี (เช่น national_id)
```

### String Format
```go
binding:"email"        // ต้องเป็น email format ที่ถูกต้อง
binding:"alphanum"     // เฉพาะ a-z, A-Z, 0-9
binding:"numeric"      // เฉพาะตัวเลข 0-9
binding:"alpha"        // เฉพาะตัวอักษร a-z, A-Z
binding:"datetime=2006-01-02"  // ต้องเป็น date format YYYY-MM-DD
```

### Enums (One Of)
```go
binding:"oneof=admin doctor nurse staff"  // ต้องเป็นค่าใดค่าหนึ่งเท่านั้น
```

### Comparisons
```go
binding:"gt=0"         // greater than 0
binding:"gte=18"       // greater than or equal 18
binding:"lt=100"       // less than 100
binding:"lte=99"       // less than or equal 99
```

### Network/URI
```go
binding:"url"          // ต้องเป็น URL ที่ถูกต้อง
binding:"uri"          // ต้องเป็น URI
binding:"ip"           // ต้องเป็น IP address
```

## ตัวอย่างการใช้งานในโปรเจค

### 1. Staff Login Request
```go
type LoginRequest struct {
    Username     string `json:"username" binding:"required,min=3,max=50"`
    Password     string `json:"password" binding:"required,min=6,max=100"`
    HospitalCode string `json:"hospital_code" binding:"required,min=2,max=10"`
}
```

**Validates:**
- ✅ Username/Password ต้องมีค่า
- ✅ Username ต้องยาว 3-50 ตัวอักษร
- ✅ Password ต้องยาว 6-100 ตัวอักษร
- ✅ HospitalCode ต้องยาว 2-10 ตัวอักษร

### 2. Create Staff Request
```go
type CreateStaffRequest struct {
    HospitalCode string  `json:"hospital_code" binding:"required,min=2,max=10"`
    Username     string  `json:"username" binding:"required,min=3,max=50,alphanum"`
    Password     string  `json:"password" binding:"required,min=6,max=100"`
    Email        *string `json:"email" binding:"omitempty,email"`
    Role         string  `json:"role" binding:"required,oneof=admin doctor nurse staff"`
}
```

**Validates:**
- ✅ Username ต้องเป็น alphanumeric เท่านั้น (ป้องกัน SQL injection)
- ✅ Email ถ้ามีต้องเป็น format ที่ถูกต้อง
- ✅ Role ต้องเป็น admin, doctor, nurse หรือ staff เท่านั้น

### 3. Patient Search Criteria
```go
type PatientSearchCriteria struct {
    NationalID  *string `json:"national_id" binding:"omitempty,len=13,numeric"`
    PassportID  *string `json:"passport_id" binding:"omitempty,min=6,max=20,alphanum"`
    DateOfBirth *string `json:"date_of_birth" binding:"omitempty,datetime=2006-01-02"`
    Email       *string `json:"email" binding:"omitempty,email"`
}
```

**Validates:**
- ✅ National ID ต้องเป็นตัวเลข 13 หลักพอดี (รูปแบบเลขบัตรประชาชนไทย)
- ✅ Passport ต้องเป็น alphanumeric ยาว 6-20 ตัวอักษร
- ✅ Date of Birth ต้องเป็น YYYY-MM-DD format
- ✅ Email ต้องเป็น format ที่ถูกต้อง

## Custom Validation Error Messages

Error messages ถูกแปลงให้เป็นภาษาอังกฤษที่อ่านง่ายอัตโนมัติใน `response.go:getValidationErrorMsg()`:

```go
func getValidationErrorMsg(fe validator.FieldError) string {
    switch fe.Tag() {
    case "required":
        return "This field is required"
    case "email":
        return "Invalid email format"
    case "min":
        return "Minimum length is " + fe.Param()
    case "max":
        return "Maximum length is " + fe.Param()
    case "len":
        return "Length must be " + fe.Param()
    case "alphanum":
        return "Only alphanumeric characters are allowed"
    case "numeric":
        return "Only numeric characters are allowed"
    case "oneof":
        return "Must be one of: " + fe.Param()
    case "datetime":
        return "Invalid date format, expected " + fe.Param()
    default:
        return "Validation failed on " + fe.Tag()
    }
}
```

**เพิ่ม custom messages:** แก้ไขฟังก์ชันนี้ใน `internal/handler/response.go`

## เพิ่ม Validation Tags ใหม่

### ขั้นตอน:

1. **เพิ่ม tag ใน struct** (`internal/domain/*.go`)
   ```go
   PhoneNumber *string `json:"phone_number" binding:"omitempty,e164"`
   ```

2. **เพิ่ม error message** ใน `response.go`
   ```go
   case "e164":
       return "Invalid phone number format (must be E.164)"
   ```

3. **Test**
   ```bash
   go build ./...
   ```

## Validation Tags ที่แนะนำเพิ่มเติม

จากเอกสาร go-playground/validator มี tags อื่นๆ ที่อาจมีประโยชน์:

```go
// Security
binding:"uuid"               // UUID format
binding:"jwt"                // JWT token format
binding:"base64"             // Base64 encoded string

// Thai-specific
binding:"len=13,numeric"     // National ID (เลขบัตรประชาชน)
binding:"len=10,numeric"     // Tax ID (เลขผู้เสียภาษี)

// Medical
binding:"iso3166_1_alpha2"   // Country code (TH)
binding:"e164"               // Phone number format (+66812345678)

// Database
binding:"uuid4"              // UUID v4
binding:"mongodb"            // MongoDB ObjectID
```

## Best Practices

### 1. ใช้ `omitempty` กับ Optional Fields
```go
Email *string `json:"email" binding:"omitempty,email"`
```
- ถ้าไม่มีค่า → skip validation
- ถ้ามีค่า → validate ว่าต้องเป็น email format

### 2. กำหนด max length ทุกครั้ง (ป้องกัน DoS)
```go
Username string `binding:"required,min=3,max=50"`
```

### 3. ใช้ `alphanum` สำหรับ usernames (ป้องกัน injection)
```go
Username string `binding:"required,alphanum"`
```

### 4. Validate Enums ด้วย `oneof`
```go
Role string `binding:"required,oneof=admin doctor nurse staff"`
```

### 5. ใช้ `datetime` สำหรับ date strings
```go
DateOfBirth *string `binding:"omitempty,datetime=2006-01-02"`
```

## การ Debug Validation Errors

### วิธีดู validation errors ใน development:

```bash
# ส่ง request ที่ invalid
curl -X POST http://localhost:8080/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "hospital_code": "H1",
    "username": "ab",
    "password": "123",
    "role": "hacker"
  }'

# จะได้ response:
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "fields": {
      "Username": "Minimum length is 3",
      "Password": "Minimum length is 6",
      "Role": "Must be one of: admin doctor nurse staff"
    }
  }
}
```

## สรุป

- ✅ **Validator ติดตั้งแล้ว**: `go-playground/validator/v10` (มากับ Gin)
- ✅ **Auto validation**: ผ่าน `ShouldBindJSON()` + `binding:` tags
- ✅ **Field-level errors**: แสดง error แยกตาม field
- ✅ **Human-readable messages**: แปลง error เป็นภาษาอังกฤษที่อ่านง่าย
- ✅ **Secure by default**: ป้องกัน injection, DoS, invalid data

## อ้างอิง

- [go-playground/validator Documentation](https://github.com/go-playground/validator)
- [Gin Binding Validation](https://gin-gonic.com/docs/examples/binding-and-validation/)
- Implementation: `backend/internal/handler/response.go:ValidationError()`
