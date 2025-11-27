package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/agnos-hospital/backend/internal/domain"
)

// HISClient interface for external Hospital Information System
type HISClient interface {
	SearchPatient(ctx context.Context, apiEndpoint, identifier string) (*domain.Patient, error)
}


// RealHISClient implements HISClient for production use
type RealHISClient struct {
	httpClient *http.Client
}

// NewRealHISClient creates a new real HIS client
func NewRealHISClient() *RealHISClient {
	return &RealHISClient{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SearchPatient searches for a patient in the external HIS via HTTP API
// apiEndpoint comes from Hospital.APIEndpoint (e.g., "https://hospital-a.api.co.th")
// identifier is national_id or passport_id
// Returns nil patient if hospital doesn't have external HIS (empty apiEndpoint)
func (r *RealHISClient) SearchPatient(ctx context.Context, apiEndpoint, identifier string) (*domain.Patient, error) {
	// If no API endpoint provided, skip external search
	// Patient service will continue with local database results
	if apiEndpoint == "" {
		return nil, nil
	}

	// Build request URL: {apiEndpoint}/patient/search/{id}
	url := fmt.Sprintf("%s/patient/search/%s", apiEndpoint, identifier)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")

	// Make HTTP request
	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call HIS API: %w", err)
	}
	defer resp.Body.Close()

	// Handle HTTP status codes
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // Patient not found
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HIS API returned status %d", resp.StatusCode)
	}

	// Parse response
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Patient *domain.Patient `json:"patient"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("HIS API returned success=false")
	}

	return response.Data.Patient, nil
}
