package domain

import "time"

// Hospital represents a hospital entity
type Hospital struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	NameTH      string    `json:"name_th"`
	NameEN      string    `json:"name_en"`
	APIEndpoint string    `json:"-"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
