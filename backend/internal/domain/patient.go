package domain

import "time"

// Patient represents a patient entity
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

// PatientSearchCriteria contains search parameters for patients
type PatientSearchCriteria struct {
	HospitalID  string  // Required - from JWT
	NationalID  *string `json:"national_id" binding:"omitempty,len=13,numeric"`
	PassportID  *string `json:"passport_id" binding:"omitempty,min=6,max=20,alphanum"`
	FirstName   *string `json:"first_name" binding:"omitempty,min=2,max=100"`
	MiddleName  *string `json:"middle_name" binding:"omitempty,min=2,max=100"`
	LastName    *string `json:"last_name" binding:"omitempty,min=2,max=100"`
	DateOfBirth *string `json:"date_of_birth" binding:"omitempty,datetime=2006-01-02"` // YYYY-MM-DD format
	PhoneNumber *string `json:"phone_number" binding:"omitempty,min=9,max=15"`
	Email       *string `json:"email" binding:"omitempty,email"`
}

// IsEmpty checks if all search criteria are empty
func (c *PatientSearchCriteria) IsEmpty() bool {
	return c.NationalID == nil &&
		c.PassportID == nil &&
		c.FirstName == nil &&
		c.MiddleName == nil &&
		c.LastName == nil &&
		c.DateOfBirth == nil &&
		c.PhoneNumber == nil &&
		c.Email == nil
}

// HasIDCriteria checks if national_id or passport_id is provided
func (c *PatientSearchCriteria) HasIDCriteria() bool {
	return c.NationalID != nil || c.PassportID != nil
}
