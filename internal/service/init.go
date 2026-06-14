package service

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/integration/outbound"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/repository"
	exampleSvc "template-service/internal/service/example"
	runtimeSvc "template-service/internal/service/runtime"
)

// ServicesContainer aggregates the application's domain-logic services.
// Used to pass the services
// to the transport and application layers.
//
// The template keeps the foundational runtime domain and one reference business domain
// example. New domains are added here following the same pattern:
// InitXxxServices(...) → clients.Xxx().BindDomain(xxx).
type ServicesContainer struct {
	runtime *runtimeSvc.Container
	example *exampleSvc.Container
}

func InitServices(
	cfg *config.Config,
	logg *logger.Logger,
	repos *repository.RepositoriesContainer,
	txManager *transaction.TxManager,
	clients *outbound.OutboundContainer,
) *ServicesContainer {
	logg.AppInfo("Started initialization of the services container")

	runtime := runtimeSvc.InitRuntimeServices(cfg.Pagination, repos, logg)
	clients.Runtime().BindDomain(runtime)
	example := exampleSvc.InitExampleServices(repos, clients, txManager, cfg.Pagination, logg)
	clients.Example().BindDomain(example)

	container := &ServicesContainer{
		runtime: runtime,
		example: example,
	}

	logg.AppInfo("Services container initialized successfully")
	return container
}

func (s *ServicesContainer) Runtime() *runtimeSvc.Container { return s.runtime }
func (s *ServicesContainer) Example() *exampleSvc.Container { return s.example }
