package jobdto

import (
	"time"

	"github.com/google/uuid"
)

// GetJobResponse is the response body of GET /api/v1/runtime/jobs/{jobId}.
type GetJobResponse struct {
	ID                uuid.UUID  `json:"id"`                           // ID is the identifier of a specific job run.
	JobType           string     `json:"job_type"`                     // JobType is the canonical name of the background task.
	Status            string     `json:"status"`                       // Status is the current or final state of the run.
	StartedAt         *time.Time `json:"started_at,omitempty"`         // StartedAt is the actual start time of the run.
	FinishedAt        *time.Time `json:"finished_at,omitempty"`        // FinishedAt is the actual finish time of the run.
	ProcessedItems *int       `json:"processed_items,omitempty"` // ProcessedItems is the number of processed items, if the task counts them.
	ErrorCount        int        `json:"error_count"`                  // ErrorCount is the number of errors within the run.
	TargetDate        *string    `json:"target_date,omitempty"`        // TargetDate is the task's business window date, if one was set.
	ErrorMessage      *string    `json:"error_message,omitempty"`      // ErrorMessage is the final error message, if the run failed.
}
