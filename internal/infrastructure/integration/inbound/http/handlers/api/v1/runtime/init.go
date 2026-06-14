package runtime

import (
	"template-service/internal/infrastructure/logger"
	"template-service/internal/service"
)

// RuntimeHandlers aggregates the HTTP handlers of the runtime domain.
type RuntimeHandlers struct {
	job *HandlerJob
}

// InitRuntimeHandlers initializes the handlers of the runtime domain.
func InitRuntimeHandlers(log *logger.Logger, services *service.ServicesContainer) *RuntimeHandlers {
	return &RuntimeHandlers{
		job: NewJobHandler(log, services.Runtime().Job()),
	}
}

// Job returns the handler for background job runs.
func (h *RuntimeHandlers) Job() *HandlerJob {
	return h.job
}
