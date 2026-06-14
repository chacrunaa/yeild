package jobdto

import (
	"time"

	"github.com/google/uuid"
)

// RerunJobResponse is the response body of POST /api/v1/runtime/jobs/{jobType}/rerun.
type RerunJobResponse struct {
	JobID     uuid.UUID  `json:"job_id"`               // JobID is the identifier of the new run created by the manual rerun.
	JobType   string     `json:"job_type"`             // JobType is the canonical name of the rerun task.
	Status    string     `json:"status"`               // Status is the initial status of the new run.
	StartedAt *time.Time `json:"started_at,omitempty"` // StartedAt is the creation and start time of the new run.
}
