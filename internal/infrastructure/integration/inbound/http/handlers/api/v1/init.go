package v1

import (
	exampleHandlers "template-service/internal/infrastructure/integration/inbound/http/handlers/api/v1/example"
	runtimeHandlers "template-service/internal/infrastructure/integration/inbound/http/handlers/api/v1/runtime"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/service"
)

// ApiV1Handlers aggregates the API v1 HTTP handlers.
// Used for handling client API requests.
type ApiV1Handlers struct {
	runtime *runtimeHandlers.RuntimeHandlers
	example *exampleHandlers.ExampleHandlers
}

// InitApiV1Handlers initializes the API v1 handlers container.
// Creates and wires up the handlers of the domain modules.
func InitApiV1Handlers(
	log *logger.Logger,
	services *service.ServicesContainer,
) *ApiV1Handlers {
	log.Info("Started initializing API v1 handlers")

	container := &ApiV1Handlers{
		runtime: runtimeHandlers.InitRuntimeHandlers(log, services),
		example: exampleHandlers.InitExampleHandlers(log, services),
	}

	log.Info("API v1 handlers initialized successfully")

	return container
}

// Runtime returns the handlers of the runtime domain.
func (h *ApiV1Handlers) Runtime() *runtimeHandlers.RuntimeHandlers {
	return h.runtime
}

// Example returns the handlers of the reference example domain.
func (h *ApiV1Handlers) Example() *exampleHandlers.ExampleHandlers {
	return h.example
}
