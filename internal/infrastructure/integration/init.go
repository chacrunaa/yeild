package integration

import (
	"template-service/internal/infrastructure/integration/inbound"
	"template-service/internal/infrastructure/integration/outbound"
	"template-service/internal/infrastructure/logger"
)

// Container aggregates the application's inbound and outbound integrations.
// Used to organize interaction
// with external systems.
type Container struct {
	inbound  inbound.InboundContainer
	outbound *outbound.OutboundContainer
	logger   *logger.Logger
}

// InitIntegration initializes the application's integration container.
// Wires together inbound and outbound integrations.
func InitIntegration(
	inbound inbound.InboundContainer,
	outbound *outbound.OutboundContainer,
	logg *logger.Logger,
) *Container {
	logg.Info("Started initialization of the integrations container")

	container := &Container{
		inbound:  inbound,
		outbound: outbound,
		logger:   logg,
	}

	logg.Info("Integrations container initialized successfully")

	return container
}

func (c *Container) Inbound() inbound.InboundContainer {
	return c.inbound
}

func (c *Container) Outbound() *outbound.OutboundContainer {
	return c.outbound
}

func (c *Container) Logger() *logger.Logger {
	return c.logger
}
