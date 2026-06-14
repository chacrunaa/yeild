package item

import (
	"context"

	exampledto "template-service/internal/infrastructure/integration/inbound/http/dto/example"

	"github.com/google/uuid"
)

// Service describes the business operations of the reference example domain over the Item entity.
//
// This is the service-layer contract: it works with inbound DTOs, orchestrates
// the repository and outbound calls (audit, outbox→notification), but knows
// nothing about the HTTP transport.
type Service interface {
	// Create creates an entity: a record in the DB, a domain event in audit, and enqueuing
	// a notification in the outbox — all within a single transaction.
	Create(ctx context.Context, actorID uuid.UUID, req exampledto.CreateItemRequest) (*exampledto.ItemView, error)

	// Get returns an entity by its identifier.
	Get(ctx context.Context, id uuid.UUID) (*exampledto.ItemView, error)

	// List returns a page of entities with filtering and pagination.
	List(ctx context.Context, req exampledto.ListItemsRequest) (*exampledto.ListItemsResponse, error)
}
