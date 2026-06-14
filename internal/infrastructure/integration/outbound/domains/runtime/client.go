package runtimedomains

import (
	"context"
	"time"

	runtimedto "template-service/internal/infrastructure/integration/outbound/domains/runtime/dto"
	runtimemapper "template-service/internal/mappers/runtime"

	"github.com/google/uuid"
)

type client struct {
	domain  DomainContainer
	timeout time.Duration
}

// NewRuntimeClient creates an outbound client for the runtime domain.
func NewRuntimeClient(domain DomainContainer, timeout time.Duration) Client {
	return &client{domain: domain, timeout: timeout}
}

func (c *client) PublishOutboxEvent(ctx context.Context, req *runtimedto.PublishOutboxEventRequest) (uuid.UUID, error) {
	if req == nil {
		return uuid.Nil, nil
	}

	reqCopy := *req
	timeoutCtx, cancel := context.WithTimeout(resolveCtx(ctx), c.timeout)
	defer cancel()

	return c.domain.Outbox().Insert(timeoutCtx, runtimemapper.ToOutboxInsertRequest(&reqCopy))
}

func (c *client) ConfirmOutboxDelivered(ctx context.Context, id uuid.UUID) error {
	timeoutCtx, cancel := context.WithTimeout(resolveCtx(ctx), c.timeout)
	defer cancel()
	return c.domain.Outbox().MarkSent(timeoutCtx, id)
}

func resolveCtx(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
