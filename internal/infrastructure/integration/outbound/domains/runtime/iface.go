package runtimedomains

import (
	"context"

	runtimedto "template-service/internal/infrastructure/integration/outbound/domains/runtime/dto"
	outboxSvc "template-service/internal/service/runtime/outbox"

	"github.com/google/uuid"
)

// Client defines the external contract of the outbound integration for the runtime domain.
type Client interface {
	// PublishOutboxEvent adds an event to runtime.outbox; returns the record ID.
	PublishOutboxEvent(ctx context.Context, req *runtimedto.PublishOutboxEventRequest) (uuid.UUID, error)

	// ConfirmOutboxDelivered marks a runtime.outbox record as delivered.
	ConfirmOutboxDelivered(ctx context.Context, id uuid.UUID) error
}

// DomainContainer is the minimal contract of the runtime domain container.
type DomainContainer interface {
	Outbox() outboxSvc.Service
}
