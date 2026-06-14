package domains

import (
	"context"

	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/logger"
)

// Job describes the interface of a background job.
type Job interface {
	// Run executes the job's business logic.
	Run(ctx context.Context) error

	// Close releases the job's resources.
	Close(ctx context.Context) error
}

// InitFunc creates a specific job with already-initialized runtime dependencies.
type InitFunc func(ctx context.Context, cfg config.Config, logg *logger.Logger) (Job, error)
