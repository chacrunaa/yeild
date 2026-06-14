package item

import (
	"time"

	"github.com/google/uuid"
)

// Item is a row of the example.item table (database projection).
//
// Reference entity: entity fields with db tags, no business logic. The mapper layer
// converts Item to service/DTO structures and back.
type Item struct {
	ID        uuid.UUID `db:"id"`         // ID is the entity identifier.
	Name      string    `db:"name"`       // Name is the human-readable name.
	Status    string    `db:"status"`     // Status is the lifecycle status (see enums/domain.ItemStatus).
	CreatedAt time.Time `db:"created_at"` // CreatedAt is the creation moment.
	UpdatedAt time.Time `db:"updated_at"` // UpdatedAt is the moment of the last change.
}

// NewItem is the insert-side DTO for creating an example.item record.
type NewItem struct {
	ID     uuid.UUID `db:"id"`     // ID is the identifier, generated in the service layer.
	Name   string    `db:"name"`   // Name is the entity name.
	Status string    `db:"status"` // Status is the initial status.
}

// ListParams holds the list selection parameters with filter and pagination.
type ListParams struct {
	Status string // Status is the status filter; an empty string means no filter.
	Limit  int    // Limit is the page size.
	Offset int    // Offset is the page offset.
}
