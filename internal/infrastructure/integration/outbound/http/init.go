package outboundhttp

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/integration/outbound/http/client/inner"
	"template-service/internal/infrastructure/logger"
)

// Container aggregates HTTP outbound clients.
//
// It is split into inner (internal platform services) and potentially outer (external
// third-party APIs). In the template only the inner extension point is kept; outer clients
// are added as integrations appear.
type Container struct {
	inner *inner.Container
}

// InitContainer initializes the HTTP outbound clients container.
func InitContainer(cfg config.OutboundConfig, log *logger.Logger) *Container {
	log.Info("Started initializing HTTP outbound container")
	c := &Container{
		inner: inner.InitContainer(cfg, log),
	}
	log.Info("HTTP outbound container initialized successfully")
	return c
}

// Inner returns the internal HTTP clients container.
func (c *Container) Inner() *inner.Container {
	return c.inner
}
