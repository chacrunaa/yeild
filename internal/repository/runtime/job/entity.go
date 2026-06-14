package job

import (
	"time"

	"github.com/google/uuid"
)

// Job corresponds to the runtime.job table and records the fact of a specific background job run.
type Job struct {
	ID                uuid.UUID  `db:"id"`                 // ID is the unique identifier of the background job run.
	JobType           string     `db:"job_type"`           // JobType is the canonical name of the background job.
	Status            string     `db:"status"`             // Status is the current state of the run (running/completed/failed, etc.).
	Attempt           int        `db:"attempt"`            // Attempt is the execution attempt number for this record.
	MaxAttempt        int        `db:"max_attempt"`        // MaxAttempt is the maximum allowed number of attempts for the run.
	ScheduledAt       time.Time  `db:"scheduled_at"`       // ScheduledAt is the moment the run was scheduled or manually triggered.
	StartedAt         *time.Time `db:"started_at"`         // StartedAt is the actual time the job started executing.
	FinishedAt        *time.Time `db:"finished_at"`        // FinishedAt is the actual time the job finished.
	ProcessedItems *int       `db:"processed_accounts"` // ProcessedItems is the number of processed items, if the job tracks such a metric.
	ErrorCount        int        `db:"error_count"`        // ErrorCount is the number of errors accumulated during job execution.
	TargetDate        *time.Time `db:"target_date"`        // TargetDate is the date of the job's business window, for example the rerun window date.
	ErrorMessage      *string    `db:"error_message"`      // ErrorMessage is the aggregated error message of a finished run.
	CreatedAt         time.Time  `db:"created_at"`         // CreatedAt is the time the run log record was created.
}
