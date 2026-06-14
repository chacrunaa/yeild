package example

import (
	"template-service/internal/infrastructure/logger"
	"template-service/internal/service"
)

// ExampleHandlers aggregates the HTTP handlers of the reference example domain.
type ExampleHandlers struct {
	item *HandlerItem
}

// InitExampleHandlers initializes the handlers of the example domain.
func InitExampleHandlers(log *logger.Logger, services *service.ServicesContainer) *ExampleHandlers {
	return &ExampleHandlers{
		item: NewItemHandler(log, services.Example().Item()),
	}
}

// Item returns the handler for the example.Item entity.
func (h *ExampleHandlers) Item() *HandlerItem {
	return h.item
}
