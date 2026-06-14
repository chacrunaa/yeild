package dto

// SuccessResponse represents the standard successful ApiV1 response.
type SuccessResponse struct {
	Success bool `json:"success"`        // Flag indicating the request succeeded
	Data    any  `json:"data,omitempty"` // Response data (may be absent)
}
