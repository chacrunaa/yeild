package job

import (
	"context"

	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	jobdto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime/job"

	"github.com/google/uuid"
)

// Service encapsulates reading background-task runs and manual rerun.
type Service interface {
	// ListJobs returns the list of runs and active locks.
	ListJobs(ctx context.Context, actorID uuid.UUID, actorRole contexthttp.RoleType, req jobdto.ListJobsRequest) (*jobdto.ListJobsResponse, error)

	// GetJob returns the detailed card of a specific run.
	GetJob(ctx context.Context, actorID uuid.UUID, actorRole contexthttp.RoleType, jobID uuid.UUID) (*jobdto.GetJobResponse, error)

	// RerunJob runs a background task again if the type is allowed and there is no active lock.
	RerunJob(ctx context.Context, actorID uuid.UUID, actorRole contexthttp.RoleType, jobType string, req jobdto.RerunJobRequest) (*jobdto.RerunJobResponse, error)

	// UpdateMetrics updates the runtime metrics of a specific run (processed_accounts, error_count).
	UpdateMetrics(ctx context.Context, jobID uuid.UUID, processedAccounts int, errorCount int) error
}
