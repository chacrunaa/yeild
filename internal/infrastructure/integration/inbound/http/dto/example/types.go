package exampledto

import (
	"time"

	dto "template-service/internal/infrastructure/integration/inbound/http/dto"

	"github.com/google/uuid"
)

// CreateItemRequest is the body of POST /api/v1/example/items.
//
// Reference input DTO: validation is described with struct tags and performed
// by infrastructure middleware (WithValidatedJSON) before reaching the handler.
type CreateItemRequest struct {
	Name   string `json:"name" validate:"required,max=200"`                          // Name is the entity name.
	Status string `json:"status" validate:"omitempty,oneof=draft active archived"`   // Status is the optional initial status (defaults to draft).
}

// ListItemsRequest is the query parameters of GET /api/v1/example/items.
type ListItemsRequest struct {
	Status  string `form:"status" validate:"omitempty,oneof=draft active archived"` // Status filters by status.
	Page    int    `form:"page" validate:"omitempty,min=1"`                         // Page is the page number.
	PerPage int    `form:"per_page" validate:"omitempty,min=1"`                     // PerPage is the page size.
}

// ItemView is the representation of the example.Item entity in API responses.
type ItemView struct {
	ID        uuid.UUID `json:"id"`         // ID is the entity identifier.
	Name      string    `json:"name"`       // Name is the entity name.
	Status    string    `json:"status"`     // Status is the current status.
	CreatedAt time.Time `json:"created_at"` // CreatedAt is the creation time.
	UpdatedAt time.Time `json:"updated_at"` // UpdatedAt is the time of the last change.
}

// ListItemsResponse is the response body of GET /api/v1/example/items.
type ListItemsResponse struct {
	Data       []ItemView     `json:"data"`       // Data are the items of the current page.
	Pagination dto.Pagination `json:"pagination"` // Pagination is the pagination metadata.
}
