package exampledomains

import (
	"context"
	"time"

	exampledto "template-service/internal/infrastructure/integration/outbound/domains/example/dto"

	"github.com/google/uuid"
)

type client struct {
	domain  DomainContainer
	timeout time.Duration
}

// NewExampleClient creates an outbound client for the example domain.
func NewExampleClient(domain DomainContainer, timeout time.Duration) Client {
	return &client{domain: domain, timeout: timeout}
}

func (c *client) GetItemSnapshot(ctx context.Context, id uuid.UUID) (*exampledto.ItemSnapshot, error) {
	timeoutCtx, cancel := context.WithTimeout(resolveCtx(ctx), c.timeout)
	defer cancel()

	view, err := c.domain.Item().Get(timeoutCtx, id)
	if err != nil {
		return nil, err
	}

	return &exampledto.ItemSnapshot{
		ID:     view.ID,
		Name:   view.Name,
		Status: view.Status,
	}, nil
}

func resolveCtx(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
