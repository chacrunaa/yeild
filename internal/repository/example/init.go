package example

import (
	"template-service/internal/infrastructure/database/postgres/transaction"
	itemRepo "template-service/internal/repository/example/item"
)

// Container aggregates the repositories of the reference example domain.
type Container struct {
	item itemRepo.Repository
}

// InitExampleRepositories initializes the repository container of the example domain.
func InitExampleRepositories(qp transaction.QuerierProvider) *Container {
	return &Container{
		item: itemRepo.NewRepository(qp),
	}
}

// Item returns the repository of the example.Item entity.
func (c *Container) Item() itemRepo.Repository {
	return c.item
}
