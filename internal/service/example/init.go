package example

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/integration/outbound"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/repository"
	itemSvc "template-service/internal/service/example/item"
)

// Container aggregates the services of the reference example domain.
type Container struct {
	item itemSvc.Service
}

// InitExampleServices initializes the service container of the example domain.
//
// Reference wiring of a domain container: repositories come from the shared container,
// outbound dependencies (runtime/outbox) come from the outbound container via
// clients, and transactions come from the shared TxManager.
func InitExampleServices(
	repos *repository.RepositoriesContainer,
	clients *outbound.OutboundContainer,
	txManager *transaction.TxManager,
	pagination config.PaginationConfig,
	log *logger.Logger,
) *Container {
	return &Container{
		item: itemSvc.NewService(
			pagination,
			repos.Example().Item(),
			clients.Runtime(),
			txManager,
			log,
		),
	}
}

// Item returns the service of the reference entity example.Item.
func (c *Container) Item() itemSvc.Service { return c.item }
