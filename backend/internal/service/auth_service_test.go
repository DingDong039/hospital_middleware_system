package service

import (
	"testing"
	"time"
)

func TestHashPassword(t *testing.T) {
	service := NewAuthService("secret", time.Hour)
	password := "testpassword123"

	hash, err := service.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Error("Hash should not be empty")
	}

	if hash == password {
		t.Error("Hash should not equal the original password")
	}
}

func TestVerifyPassword(t *testing.T) {
	service := NewAuthService("secret", time.Hour)
	password := "testpassword123"

	hash, _ := service.HashPassword(password)

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
	}{
		{
			name:     "Valid password",
			password: password,
			hash:     hash,
			want:     true,
		},
		{
			name:     "Invalid password",
			password: "wrongpassword",
			hash:     hash,
			want:     false,
		},
		{
			name:     "Empty password",
			password: "",
			hash:     hash,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.VerifyPassword(tt.password, tt.hash)
			if got != tt.want {
				t.Errorf("VerifyPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateToken(t *testing.T) {
	service := NewAuthService("secret", time.Hour)

	token, expiresAt, err := service.GenerateToken("staff-id", "hospital-id", "username")
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	if token == "" {
		t.Error("Token should not be empty")
	}

	if expiresAt.IsZero() {
		t.Error("ExpiresAt should not be zero")
	}

	if expiresAt.Before(time.Now()) {
		t.Error("ExpiresAt should be in the future")
	}
}

func TestValidateToken(t *testing.T) {
	service := NewAuthService("secret", time.Hour)

	staffID := "staff-id"
	hospitalID := "hospital-id"
	username := "testuser"

	token, _, err := service.GenerateToken(staffID, hospitalID, username)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	claims, err := service.ValidateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims.StaffID != staffID {
		t.Errorf("StaffID = %s, want %s", claims.StaffID, staffID)
	}

	if claims.HospitalID != hospitalID {
		t.Errorf("HospitalID = %s, want %s", claims.HospitalID, hospitalID)
	}

	if claims.Username != username {
		t.Errorf("Username = %s, want %s", claims.Username, username)
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	service := NewAuthService("secret", time.Hour)

	tests := []struct {
		name  string
		token string
	}{
		{"Empty token", ""},
		{"Invalid token", "invalid.token.here"},
		{"Malformed token", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.ValidateToken(tt.token)
			if err == nil {
				t.Error("Expected error for invalid token")
			}
		})
	}
}

func TestValidateTokenWrongSecret(t *testing.T) {
	service1 := NewAuthService("secret1", time.Hour)
	service2 := NewAuthService("secret2", time.Hour)

	token, _, _ := service1.GenerateToken("staff-id", "hospital-id", "username")

	_, err := service2.ValidateToken(token)
	if err == nil {
		t.Error("Expected error when validating with wrong secret")
	}
}
