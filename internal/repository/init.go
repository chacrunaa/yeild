package repository

import (
	gormadapter "template-service/internal/infrastructure/database/gorm/adapter"
	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/logger"
	exampleRepo "template-service/internal/repository/example"
	runtimeRepo "template-service/internal/repository/runtime"
)

// RepositoriesContainer aggregates the application's domain repository containers.
//
// Used to access data from the service layer.
type RepositoriesContainer struct {
	qp      transaction.QuerierProvider
	runtime *runtimeRepo.Container
	example *exampleRepo.Container
}

// InitRepositories initializes the application's repository container.
//
// Creates the domain repository containers for working with the database.
func InitRepositories(
	qp transaction.QuerierProvider,
	gormDB *gormadapter.GormDB,
	logg *logger.Logger,
) *RepositoriesContainer {
	logg.AppInfo("Started initializing the repositories container")

	container := &RepositoriesContainer{
		qp:      qp,
		runtime: runtimeRepo.InitRuntimeRepositories(qp),
		example: exampleRepo.InitExampleRepositories(qp),
	}

	logg.AppInfo("Repositories container initialized successfully")

	return container
}

// QP returns the QuerierProvider for use in infrastructure clients.
func (r *RepositoriesContainer) QP() transaction.QuerierProvider {
	return r.qp
}

// Runtime returns the repository container of the runtime domain.
func (r *RepositoriesContainer) Runtime() *runtimeRepo.Container {
	return r.runtime
}

// Example returns the repository container of the reference example domain.
func (r *RepositoriesContainer) Example() *exampleRepo.Container {
	return r.example
}
