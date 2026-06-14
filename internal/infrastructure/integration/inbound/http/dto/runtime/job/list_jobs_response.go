package jobdto

import (
	dto "template-service/internal/infrastructure/integration/inbound/http/dto"
	"time"

	"github.com/google/uuid"
)

// JobListItem is brief information about a background task run.
type JobListItem struct {
	ID                uuid.UUID  `json:"id"`                           // ID is the job run identifier.
	JobType           string     `json:"job_type"`                     // JobType is the canonical name of the background task.
	Status            string     `json:"status"`                       // Status is the current or final state of the run.
	StartedAt         *time.Time `json:"started_at,omitempty"`         // StartedAt is the actual start time of the run.
	FinishedAt        *time.Time `json:"finished_at,omitempty"`        // FinishedAt is the actual finish time of the run.
	DurationSeconds   *int       `json:"duration_seconds,omitempty"`   // DurationSeconds is the duration of the completed run in seconds.
	ProcessedItems *int       `json:"processed_items,omitempty"` // ProcessedItems is the number of processed items, if the task counts them.
	ErrorCount        int        `json:"error_count"`                  // ErrorCount is the number of errors within the run.
	TargetDate        *string    `json:"target_date,omitempty"`        // TargetDate is the task's business window date, if one was set.
}

// JobLockItem is an active lock on a background task.
type JobLockItem struct {
	JobType     string    `json:"job_type"`     // JobType is the background task type for which a lock is currently active.
	LockedUntil time.Time `json:"locked_until"` // LockedUntil is the expiration time of the current lock.
}

// ListJobsResponse is the response body of GET /api/v1/runtime/jobs.
type ListJobsResponse struct {
	Data       []JobListItem  `json:"data"`       // Data are the items of the current page of the run list.
	Locks      []JobLockItem  `json:"locks"`      // Locks are the active job locks, showing the tasks currently running.
	Pagination dto.Pagination `json:"pagination"` // Pagination is the pagination metadata of the run list.
}
