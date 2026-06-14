package runtimemapper

import (
	"testing"
	"time"

	jobdto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime/job"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestToListJobsParams verifies the mapping of query filters into repository params.
// The mapper must preserve pagination and not create nil/non-nil discrepancies for optional filters.
// This keeps the thin transport-to-repository mapping out of the service layer.
func TestToListJobsParams(t *testing.T) {
	// ARRANGE
	req := jobdto.ListJobsRequest{
		JobType: "template",
		Status:  "completed",
	}

	// ACT
	params := ToListJobsParams(req, 2, 50)

	// ASSERT
	assert.Equal(t, 2, params.Page)
	assert.Equal(t, 50, params.PerPage)
	require.NotNil(t, params.JobType)
	require.NotNil(t, params.Status)
	assert.Equal(t, "template", *params.JobType)
	assert.Equal(t, "completed", *params.Status)
}

// TestToListJobsResponse verifies assembling the run list with duration and active lock records.
// The mapper must compute duration_seconds only when both started_at and finished_at are present.
// The test keeps the structure of the monitor response for GET /runtime/jobs.
func TestToListJobsResponse(t *testing.T) {
	// ARRANGE
	startedAt := time.Date(2026, time.April, 10, 12, 0, 0, 0, time.UTC)
	finishedAt := startedAt.Add(90 * time.Second)
	targetDate := time.Date(2026, time.April, 9, 0, 0, 0, 0, time.UTC)

	response := ToListJobsResponse(
		[]*jobRepo.Job{
			{
				ID:                uuid.New(),
				JobType:           "template",
				Status:            "completed",
				StartedAt:         &startedAt,
				FinishedAt:        &finishedAt,
				ProcessedItems: intPtr(12),
				ErrorCount:        1,
				TargetDate:        &targetDate,
			},
		},
		[]*jobLockRepo.Lock{
			{JobType: "template", LockedUntil: startedAt.Add(time.Hour)},
		},
		1,
		1,
		20,
	)

	// ASSERT
	require.NotNil(t, response)
	assert.Len(t, response.Data, 1)
	assert.Len(t, response.Locks, 1)
	require.NotNil(t, response.Data[0].DurationSeconds)
	assert.Equal(t, 90, *response.Data[0].DurationSeconds)
	require.NotNil(t, response.Data[0].TargetDate)
	assert.Equal(t, "2026-04-09", *response.Data[0].TargetDate)
}

// TestToGetJobResponse verifies the card of a specific run with an optional error_message.
// The mapper must preserve all fields of the run model and correctly format target_date.
// This matters for the detail endpoint.
func TestToGetJobResponse(t *testing.T) {
	// ARRANGE
	targetDate := time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC)
	errorMessage := "subprocess failed"
	item := &jobRepo.Job{
		ID:           uuid.New(),
		JobType:      "token-validation",
		Status:       "failed",
		ErrorCount:   2,
		TargetDate:   &targetDate,
		ErrorMessage: &errorMessage,
	}

	// ACT
	response := ToGetJobResponse(item)

	// ASSERT
	require.NotNil(t, response)
	assert.Equal(t, item.ID, response.ID)
	assert.Equal(t, item.JobType, response.JobType)
	assert.Equal(t, item.Status, response.Status)
	require.NotNil(t, response.TargetDate)
	assert.Equal(t, "2026-04-08", *response.TargetDate)
	assert.Equal(t, &errorMessage, response.ErrorMessage)
}

// TestToRerunJobResponse verifies the short response DTO for a manual rerun.
// It should keep only the run identifier, type, status, and start time.
// This keeps the compact contract of POST /runtime/jobs/{jobType}/rerun.
func TestToRerunJobResponse(t *testing.T) {
	// ARRANGE
	startedAt := time.Date(2026, time.April, 10, 14, 0, 0, 0, time.UTC)
	item := &jobRepo.Job{
		ID:        uuid.New(),
		JobType:   "template",
		Status:    "running",
		StartedAt: &startedAt,
	}

	// ACT
	response := ToRerunJobResponse(item)

	// ASSERT
	require.NotNil(t, response)
	assert.Equal(t, item.ID, response.JobID)
	assert.Equal(t, item.JobType, response.JobType)
	assert.Equal(t, item.Status, response.Status)
	assert.Equal(t, item.StartedAt, response.StartedAt)
}

func intPtr(v int) *int {
	return &v
}
