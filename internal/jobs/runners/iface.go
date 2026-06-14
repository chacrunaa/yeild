package runners

import (
	"context"
	config "template-service/internal/bootstrap/data"
	"template-service/internal/constants/business/runtime/enums/domain/jobs"
	"template-service/internal/infrastructure/logger"
	runtimeRepo "template-service/internal/repository/runtime"
)

// Executor describes the minimal runtime contract required by the runner layer.
type Executor interface {
	Runtime() *runtimeRepo.Container
	Logger() *logger.Logger
	Config() *config.Config
	Execution() jobs.RuntimeJobExecution
	Shutdown(context.Context) error
}
