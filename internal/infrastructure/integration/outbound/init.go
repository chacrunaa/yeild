package outbound

import (
	"context"
	config "template-service/internal/bootstrap/data"
	outbounddomains "template-service/internal/infrastructure/integration/outbound/domains"
	exampledomains "template-service/internal/infrastructure/integration/outbound/domains/example"
	notificationdomains "template-service/internal/infrastructure/integration/outbound/domains/notification"
	runtimedomains "template-service/internal/infrastructure/integration/outbound/domains/runtime"
	outboundhttp "template-service/internal/infrastructure/integration/outbound/http"
	"template-service/internal/infrastructure/logger"
)

// OutboundContainer aggregates the application's outbound dependencies.
type OutboundContainer struct {
	domains *outbounddomains.Container
	http    *outboundhttp.Container
}

// InitOutbound initializes the outbound integrations container.
func InitOutbound(
	_ context.Context,
	cfg config.Config,
	logg *logger.Logger,
) *OutboundContainer {
	logg.Info("Started initializing outbound container")

	httpContainer := outboundhttp.InitContainer(cfg.Outbound, logg)

	container := &OutboundContainer{
		domains: outbounddomains.InitContainer(cfg.Outbound.AsyncTimeout),
		http:    httpContainer,
	}

	logg.Info("Outbound container initialized successfully")
	return container
}

// Runtime returns the outbound client container of the runtime domain.
func (c *OutboundContainer) Runtime() *runtimedomains.Container {
	return c.domains.Runtime()
}

// Example returns the outbound client container of the reference domain example.
func (c *OutboundContainer) Example() *exampledomains.Container {
	return c.domains.Example()
}

// Notification returns the outbound client (port) container of the notification domain.
func (c *OutboundContainer) Notification() *notificationdomains.Container {
	return c.domains.Notification()
}

// Domains returns the container of domain outbound integrations.
func (c *OutboundContainer) Domains() *outbounddomains.Container {
	return c.domains
}

// HTTP returns the container of outbound HTTP clients.
func (c *OutboundContainer) HTTP() *outboundhttp.Container {
	return c.http
}
