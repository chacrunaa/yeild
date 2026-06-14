package runtime

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/jobs/launcher"
	"template-service/internal/repository"
	idempotencyKeySvc "template-service/internal/service/runtime/idempotency_key"
	jobSvc "template-service/internal/service/runtime/job"
	outboxSvc "template-service/internal/service/runtime/outbox"
)

// Container aggregates the services of the runtime domain.
type Container struct {
	job            jobSvc.Service
	outbox         outboxSvc.Service
	idempotencyKey idempotencyKeySvc.Service
}

// InitRuntimeServices initializes the service container of the runtime domain.
func InitRuntimeServices(
	cfg config.PaginationConfig,
	repos *repository.RepositoriesContainer,
	log *logger.Logger,
) *Container {
	return &Container{
		job: jobSvc.NewService(
			cfg,
			repos.Runtime().Job(),
			repos.Runtime().JobLock(),
			launcher.NewCommandLauncher(),
			log,
		),
		outbox:         outboxSvc.NewService(repos.Runtime().Outbox(), log),
		idempotencyKey: idempotencyKeySvc.NewService(repos.Runtime().IdempotencyKey(), log),
	}
}

func (c *Container) Job() jobSvc.Service                       { return c.job }
func (c *Container) Outbox() outboxSvc.Service                 { return c.outbox }
func (c *Container) IdempotencyKey() idempotencyKeySvc.Service { return c.idempotencyKey }
