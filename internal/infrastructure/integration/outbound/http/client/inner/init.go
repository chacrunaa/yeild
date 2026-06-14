package inner

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/logger"
)

// Container aggregates HTTP clients for the platform's internal services.
//
// Extension point: clients to internal services called over HTTP are registered
// here (for example, a future notification-service client). In the template the
// container is empty — the developer implementing the notification domain adds
// their transport client here, following the example of outer clients for external APIs.
type Container struct{}

// InitContainer initializes the internal HTTP clients container.
func InitContainer(_ config.OutboundConfig, _ *logger.Logger) *Container {
	return &Container{}
}
