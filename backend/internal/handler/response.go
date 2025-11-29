package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo represents error details
type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Fields  map[string]string      `json:"fields,omitempty"` // Field-level validation errors
}

// Error codes
const (
	ErrCodeValidation       = "VALIDATION_ERROR"
	ErrCodeDuplicateUser    = "DUPLICATE_USERNAME"
	ErrCodeInvalidHospital  = "INVALID_HOSPITAL"
	ErrCodeUnauthorized     = "UNAUTHORIZED"
	ErrCodeInvalidCreds     = "INVALID_CREDENTIALS"
	ErrCodeTokenExpired     = "TOKEN_EXPIRED"
	ErrCodeHospitalMismatch = "HOSPITAL_MISMATCH"
	ErrCodeAccountInactive  = "ACCOUNT_INACTIVE"
	ErrCodeInternal         = "INTERNAL_ERROR"
)

// Success sends a success response
func Success(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error sends an error response
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

// ValidationError sends a validation error response with detailed field errors
func ValidationError(c *gin.Context, err error) {
	// Try to extract validator.ValidationErrors
	fieldErrors := make(map[string]string)

	if errors, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range errors {
			fieldErrors[fe.Field()] = getValidationErrorMsg(fe)
		}

		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error: &ErrorInfo{
				Code:    ErrCodeValidation,
				Message: "Validation failed",
				Fields:  fieldErrors,
			},
		})
		return
	}

	// Fallback to simple error message
	Error(c, http.StatusBadRequest, ErrCodeValidation, err.Error())
}

// getValidationErrorMsg returns a human-readable error message for a field error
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

// UnauthorizedError sends an unauthorized error response
func UnauthorizedError(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, ErrCodeUnauthorized, message)
}

// InternalError sends an internal server error response
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, ErrCodeInternal, message)
}
