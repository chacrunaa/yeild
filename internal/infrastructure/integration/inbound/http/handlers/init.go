package handlers

import (
	"template-service/internal/infrastructure/integration/inbound/http/handlers/api/v1"
	"template-service/internal/infrastructure/integration/inbound/http/handlers/system"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/service"
)

// Handlers aggregates the application's HTTP handlers.
// Used for handling
// system and API requests.
type Handlers struct {
	system *system.SystemHandlers
	apiV1  *v1.ApiV1Handlers
}

// InitHandlers initializes the HTTP handlers container.
// Creates the system and API v1 handlers.
func InitHandlers(
	log *logger.Logger,
	services *service.ServicesContainer,
	db system.Pinger,
) *Handlers {
	log.Info("Started initializing HTTP handlers")

	container := &Handlers{
		system: system.InitSystemHandlers(db),
		apiV1:  v1.InitApiV1Handlers(log, services),
	}

	log.Info("HTTP handlers initialized successfully")

	return container
}

func (h *Handlers) System() *system.SystemHandlers {
	return h.system
}

func (h *Handlers) ApiV1() *v1.ApiV1Handlers {
	return h.apiV1
}
