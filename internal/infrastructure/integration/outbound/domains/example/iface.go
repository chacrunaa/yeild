package exampledomains

import (
	"context"

	exampledto "template-service/internal/infrastructure/integration/outbound/domains/example/dto"
	itemSvc "template-service/internal/service/example/item"

	"github.com/google/uuid"
)

// Client defines the external contract of the outbound integration for the reference domain example.
//
// This is how the domain "exposes" itself to others: other domains call example only through
// this interface (clients.Example()...), without directly importing its services.
type Client interface {
	// GetItemSnapshot returns a slice of the example.Item entity for the calling domain.
	GetItemSnapshot(ctx context.Context, id uuid.UUID) (*exampledto.ItemSnapshot, error)
}

// DomainContainer is the minimal contract of the example domain's service container.
type DomainContainer interface {
	Item() itemSvc.Service
}
