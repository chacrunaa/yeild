package item

import (
	"context"

	"github.com/google/uuid"
)

// Repository describes access to the example.item table.
//
// Reference repository contract: CRUD operations accept/return entity DTOs and
// know nothing about HTTP or business orchestration. The implementation works through
// QuerierProvider, so it correctly participates in transactions (WithTx).
type Repository interface {
	// Insert adds a new example.item record.
	Insert(ctx context.Context, item *NewItem) error

	// GetByID returns a record by identifier; a nil result + nil error if not found.
	GetByID(ctx context.Context, id uuid.UUID) (*Item, error)

	// List returns a page of records by the filtering and pagination parameters.
	List(ctx context.Context, params ListParams) ([]*Item, error)

	// Count returns the total number of records matching the filter (for pagination).
	Count(ctx context.Context, status string) (int, error)
}
