package dto

import (
	enumdomains "template-service/internal/constants/technical"
)

// ErrorResponse is the standard HTTP error response.
type ErrorResponse struct {
	Success bool     `json:"success"`  // Always false
	Error   AppError `json:"response"` // Error data
}

// AppError is an application error at the service ↔ integration boundary.
type AppError struct {
	Code          int           `json:"code"`              // HTTP code
	BusinessError BusinessError `json:"business_error"`    // Business error
	Details       any           `json:"details,omitempty"` // Details
}

// BusinessError is a registry entry of a business code in the "SSDDPPNN" format.
type BusinessError struct {
	Code      string                    `json:"code"`                // Business code "SSDDPPNN"
	Title     string                    `json:"title,omitempty"`     // Short title (RU)
	Message   string                    `json:"message"`             // User-facing message (RU)
	Retryable bool                      `json:"retryable,omitempty"` // Whether the request can be retried
	Severity  enumdomains.ErrorSeverity `json:"severity,omitempty"`  // info/warning/error/critical
}

func (e *BusinessError) Error() string {
	return e.Message
}

// Error implements the error interface.
func (e *AppError) Error() string {
	return e.BusinessError.Message
}
