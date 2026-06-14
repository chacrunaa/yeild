package runtime

import (
	"template-service/internal/infrastructure/database/postgres/transaction"
	idempotencyKeyRepo "template-service/internal/repository/runtime/idempotency_key"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"
	outboxRepo "template-service/internal/repository/runtime/outbox"
	processEventRepo "template-service/internal/repository/runtime/process_event"
)

// Container aggregates the repositories of the runtime domain.
type Container struct {
	job            jobRepo.Repository
	jobLock        jobLockRepo.Repository
	processedEvent processEventRepo.Repository
	outbox         outboxRepo.Repository
	idempotencyKey idempotencyKeyRepo.Repository
}

// NewContainer assembles the runtime container from ready-made repositories.
// Used in tests and in places where the dependencies are already prepared externally.
func NewContainer(
	job jobRepo.Repository,
	jobLock jobLockRepo.Repository,
	processedEvent processEventRepo.Repository,
	outbox outboxRepo.Repository,
	idempotencyKey idempotencyKeyRepo.Repository,
) *Container {
	return &Container{
		job:            job,
		jobLock:        jobLock,
		processedEvent: processedEvent,
		outbox:         outbox,
		idempotencyKey: idempotencyKey,
	}
}

func InitRuntimeRepositories(qp transaction.QuerierProvider) *Container {
	return &Container{
		job:            jobRepo.NewRepository(qp),
		jobLock:        jobLockRepo.NewRepository(qp),
		processedEvent: processEventRepo.NewRepository(qp),
		outbox:         outboxRepo.NewRepository(qp),
		idempotencyKey: idempotencyKeyRepo.NewRepository(qp),
	}
}

func (c *Container) Job() jobRepo.Repository                       { return c.job }
func (c *Container) JobLock() jobLockRepo.Repository               { return c.jobLock }
func (c *Container) ProcessedEvent() processEventRepo.Repository   { return c.processedEvent }
func (c *Container) Outbox() outboxRepo.Repository                 { return c.outbox }
func (c *Container) IdempotencyKey() idempotencyKeyRepo.Repository { return c.idempotencyKey }
