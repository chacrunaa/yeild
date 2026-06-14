package jobs

import (
	"context"
	"template-service/internal/constants/business/runtime/enums/domain/jobs"
	msg "template-service/internal/constants/business/runtime/message"

	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/database/postgres"
	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/logger"
	runtimeRepo "template-service/internal/repository/runtime"
)

// Executor encapsulates the runtime dependencies of a single job process.
type Executor struct {
	runtime   *runtimeRepo.Container
	db        *postgres.DB
	logg      *logger.Logger
	config    *config.Config
	execution jobs.RuntimeJobExecution
}

// New initializes the runtime container of a specific background job.
func New(ctx context.Context, cfg config.Config, name string) *Executor {
	logg := logger.MustInit(cfg.App.Env)
	db := postgres.MustInit(ctx, logg, cfg.Database)
	qp := transaction.NewDBQuerierProvider(db.Pool())

	return &Executor{
		runtime:   runtimeRepo.InitRuntimeRepositories(qp),
		db:        db,
		logg:      logg,
		config:    &cfg,
		execution: jobs.RuntimeJobType(name).Execution(),
	}
}

func (e *Executor) Runtime() *runtimeRepo.Container     { return e.runtime }
func (e *Executor) Logger() *logger.Logger              { return e.logg }
func (e *Executor) Config() *config.Config              { return e.config }
func (e *Executor) Execution() jobs.RuntimeJobExecution { return e.execution }

// Shutdown releases the job runtime resources: the database.
func (e *Executor) Shutdown(ctx context.Context) error {
	if e == nil {
		return nil
	}

	if e.db != nil {
		e.logg.AppInfo(msg.JobDBCloseLog)
		e.db.Close()
	}

	return nil
}
