package job

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository describes access to the background job run log.
type Repository interface {
	// List returns the list of runs by filters and pagination.
	List(ctx context.Context, params ListParams) ([]*Job, error)

	// Count returns the number of runs taking the list filters into account.
	Count(ctx context.Context, params ListParams) (int, error)

	// FindByID returns a specific run by identifier.
	FindByID(ctx context.Context, jobID uuid.UUID) (*Job, error)

	// CreateRunning creates a background job run record with the running status.
	CreateRunning(ctx context.Context, jobType string, targetDate *time.Time) (*Job, error)

	// MarkCompleted records the successful completion of a run.
	MarkCompleted(ctx context.Context, jobID uuid.UUID) error

	// MarkFailed records that the run did not happen or failed before the main execution.
	MarkFailed(ctx context.Context, jobID uuid.UUID, errorMessage string) error

	// UpdateMetrics updates the run metrics — the number of processed entities and errors.
	UpdateMetrics(ctx context.Context, jobID uuid.UUID, processedAccounts int, errorCount int) error
}
