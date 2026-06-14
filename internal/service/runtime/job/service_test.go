package job

import (
	"context"
	"errors"
	"testing"
	"time"

	config "template-service/internal/bootstrap/data"
	runtimeenums "template-service/internal/constants/business/runtime/enums/codes"
	jobs2 "template-service/internal/constants/business/runtime/enums/domain/jobs"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	dto "template-service/internal/infrastructure/integration/inbound/http/dto"
	jobdto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime/job"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/jobs/launcher"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testRuntimeBoomError = "boom"
	testActorRole        = contexthttp.RoleType("admin")
)

type fakeJobRepository struct {
	list       func(ctx context.Context, params jobRepo.ListParams) ([]*jobRepo.Job, error)
	count      func(ctx context.Context, params jobRepo.ListParams) (int, error)
	findByID   func(ctx context.Context, jobID uuid.UUID) (*jobRepo.Job, error)
	createRun  func(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error)
	markDone   func(ctx context.Context, jobID uuid.UUID) error
	markFailed func(ctx context.Context, jobID uuid.UUID, errorMessage string) error
}

func (f *fakeJobRepository) List(ctx context.Context, params jobRepo.ListParams) ([]*jobRepo.Job, error) {
	return f.list(ctx, params)
}
func (f *fakeJobRepository) Count(ctx context.Context, params jobRepo.ListParams) (int, error) {
	return f.count(ctx, params)
}
func (f *fakeJobRepository) FindByID(ctx context.Context, jobID uuid.UUID) (*jobRepo.Job, error) {
	return f.findByID(ctx, jobID)
}
func (f *fakeJobRepository) CreateRunning(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error) {
	return f.createRun(ctx, jobType, targetDate)
}
func (f *fakeJobRepository) MarkCompleted(ctx context.Context, jobID uuid.UUID) error {
	return f.markDone(ctx, jobID)
}
func (f *fakeJobRepository) MarkFailed(ctx context.Context, jobID uuid.UUID, errorMessage string) error {
	return f.markFailed(ctx, jobID, errorMessage)
}
func (f *fakeJobRepository) UpdateMetrics(context.Context, uuid.UUID, int, int) error {
	return nil
}

type fakeJobLockRepository struct {
	acquire    func(ctx context.Context, jobType string, ttl time.Duration) (bool, error)
	isLocked   func(ctx context.Context, jobType string) (bool, error)
	listActive func(ctx context.Context) ([]*jobLockRepo.Lock, error)
	refresh    func(ctx context.Context, jobType string, ttl time.Duration) error
	release    func(ctx context.Context, jobType string) error
}

func (f *fakeJobLockRepository) Acquire(ctx context.Context, jobType string, ttl time.Duration) (bool, error) {
	return f.acquire(ctx, jobType, ttl)
}
func (f *fakeJobLockRepository) IsLocked(ctx context.Context, jobType string) (bool, error) {
	return f.isLocked(ctx, jobType)
}
func (f *fakeJobLockRepository) ListActive(ctx context.Context) ([]*jobLockRepo.Lock, error) {
	return f.listActive(ctx)
}
func (f *fakeJobLockRepository) Refresh(ctx context.Context, jobType string, ttl time.Duration) error {
	return f.refresh(ctx, jobType, ttl)
}
func (f *fakeJobLockRepository) Release(ctx context.Context, jobType string) error {
	return f.release(ctx, jobType)
}

type fakeRunner struct {
	start func(jobType string, targetDate *string, jobID *uuid.UUID) error
}

func (f *fakeRunner) Start(jobType string, targetDate *string, jobID *uuid.UUID) error {
	return f.start(jobType, targetDate, jobID)
}

var _ launcher.Launcher = (*fakeRunner)(nil)

// TestListJobs_Success verifies successful return of the list of runs together with active lock records.
// The test asserts that the service combines jobs and locks into one response and applies normalized pagination.
// This is the main happy path for the monitoring endpoint.
func TestListJobs_Success(t *testing.T) {
	// ARRANGE
	startedAt := time.Date(2026, time.April, 10, 12, 0, 0, 0, time.UTC)
	finishedAt := startedAt.Add(5 * time.Minute)
	svc := prepareRuntimeJobService(
		&fakeJobRepository{
			list: func(ctx context.Context, params jobRepo.ListParams) ([]*jobRepo.Job, error) {
				assert.Equal(t, 1, params.Page)
				assert.Equal(t, 20, params.PerPage)
				return []*jobRepo.Job{
					{
						ID:         uuid.New(),
						JobType:    string(jobs2.JobNameTemplate),
						Status:     "completed",
						StartedAt:  &startedAt,
						FinishedAt: &finishedAt,
						ErrorCount: 0,
					},
				}, nil
			},
			count: func(context.Context, jobRepo.ListParams) (int, error) { return 1, nil },
		},
		&fakeJobLockRepository{
			listActive: func(context.Context) ([]*jobLockRepo.Lock, error) {
				return []*jobLockRepo.Lock{{JobType: string(jobs2.JobNameTemplate), LockedUntil: startedAt.Add(time.Hour)}}, nil
			},
		},
		&fakeRunner{},
	)

	// ACT
	res, err := svc.ListJobs(context.Background(), uuid.New(), testActorRole, jobdto.ListJobsRequest{})

	// ASSERT
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Len(t, res.Data, 1)
	assert.Len(t, res.Locks, 1)
	assert.Equal(t, string(jobs2.JobNameTemplate), res.Data[0].JobType)
	assert.Equal(t, string(jobs2.JobNameTemplate), res.Locks[0].JobType)
}

// TestGetJob_NotFound verifies the 404 scenario for a missing run.
// The repository returns nil, and the service must convert this into the domain error job.not_found.
// This way the API does not return an empty 200 response for a nonexistent jobId.
func TestGetJob_NotFound(t *testing.T) {
	// ARRANGE
	svc := prepareRuntimeJobService(
		&fakeJobRepository{
			findByID: func(context.Context, uuid.UUID) (*jobRepo.Job, error) { return nil, nil },
		},
		&fakeJobLockRepository{},
		&fakeRunner{},
	)

	// ACT
	_, err := svc.GetJob(context.Background(), uuid.New(), testActorRole, uuid.New())

	// ASSERT
	require.Error(t, err)
	var appErr *dto.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, runtimeenums.JobNotFound.Code(), appErr.BusinessError.Code)
}

// TestRerunJob_InvalidDate verifies validation of the manual rerun date.
// The service must stop the scenario before the lock check and creation of runtime.job if the date format is invalid.
// This maintains the correct contract of POST /runtime/jobs/{jobType}/rerun.
func TestRerunJob_InvalidDate(t *testing.T) {
	// ARRANGE
	date := "2026/04/10"
	svc := prepareRuntimeJobService(
		&fakeJobRepository{},
		&fakeJobLockRepository{},
		&fakeRunner{},
	)

	// ACT
	_, err := svc.RerunJob(context.Background(), uuid.New(), testActorRole, string(jobs2.JobNameTemplate), jobdto.RerunJobRequest{Date: &date})

	// ASSERT
	require.Error(t, err)
	var appErr *dto.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, systemenums.ValidationDate.Code(), appErr.BusinessError.Code)
}

// TestRerunJob_AlreadyRunning verifies the conflict when there is an active job_lock.
// Even with a valid job_type, the service must not create a new run if the lock has not yet expired.
// The test maintains the idempotent protection of the rerun endpoint.
func TestRerunJob_AlreadyRunning(t *testing.T) {
	// ARRANGE
	svc := prepareRuntimeJobService(
		&fakeJobRepository{},
		&fakeJobLockRepository{
			isLocked: func(context.Context, string) (bool, error) { return true, nil },
		},
		&fakeRunner{},
	)

	// ACT
	_, err := svc.RerunJob(context.Background(), uuid.New(), testActorRole, string(jobs2.JobNameTemplate), jobdto.RerunJobRequest{})

	// ASSERT
	require.Error(t, err)
	var appErr *dto.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, runtimeenums.JobAlreadyRunning.Code(), appErr.BusinessError.Code)
}

// TestRerunJob_Success verifies a successful manual job launch and passing the optional date to the runner.
// The service must create runtime.job, then start the subprocess and return the already-created job_id.
// The test additionally asserts that target_date is preserved.
func TestRerunJob_Success(t *testing.T) {
	// ARRANGE
	date := "2026-04-09"
	startedAt := time.Date(2026, time.April, 10, 13, 0, 0, 0, time.UTC)
	expectedDate, err := time.Parse("2006-01-02", date)
	require.NoError(t, err)
	called := false

	svc := prepareRuntimeJobService(
		&fakeJobRepository{
			createRun: func(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error) {
				require.NotNil(t, targetDate)
				assert.Equal(t, expectedDate, *targetDate)
				return &jobRepo.Job{
					ID:        uuid.New(),
					JobType:   jobType,
					Status:    "running",
					StartedAt: &startedAt,
				}, nil
			},
		},
		&fakeJobLockRepository{
			isLocked: func(context.Context, string) (bool, error) { return false, nil },
		},
		&fakeRunner{
			start: func(jobType string, targetDate *string, jobID *uuid.UUID) error {
				called = true
				assert.Equal(t, string(jobs2.JobNameTemplate), jobType)
				require.NotNil(t, targetDate)
				assert.Equal(t, date, *targetDate)
				require.NotNil(t, jobID)
				return nil
			},
		},
	)

	// ACT
	res, err := svc.RerunJob(context.Background(), uuid.New(), testActorRole, string(jobs2.JobNameTemplate), jobdto.RerunJobRequest{Date: &date})

	// ASSERT
	require.NoError(t, err)
	assert.True(t, called)
	require.NotNil(t, res)
	assert.Equal(t, string(jobs2.JobNameTemplate), res.JobType)
	assert.Equal(t, "running", res.Status)
}

// TestRerunJob_RunnerFailureMarksJobFailed verifies fault tolerance when the subprocess fails to start.
// The service must mark the already-created runtime.job record as failed so the log does not hang in running.
// This preserves the consistency of the run log even on an exec error.
func TestRerunJob_RunnerFailureMarksJobFailed(t *testing.T) {
	// ARRANGE
	jobID := uuid.New()
	markFailedCalled := false
	svc := prepareRuntimeJobService(
		&fakeJobRepository{
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
			},
			markFailed: func(context.Context, uuid.UUID, string) error {
				markFailedCalled = true
				return nil
			},
		},
		&fakeJobLockRepository{
			isLocked: func(context.Context, string) (bool, error) { return false, nil },
		},
		&fakeRunner{
			start: func(string, *string, *uuid.UUID) error { return errors.New(testRuntimeBoomError) },
		},
	)

	// ACT
	_, err := svc.RerunJob(context.Background(), uuid.New(), testActorRole, string(jobs2.JobNameTemplate), jobdto.RerunJobRequest{})

	// ASSERT
	require.Error(t, err)
	assert.True(t, markFailedCalled)
}

func prepareRuntimeJobService(
	jobs *fakeJobRepository,
	jobLocks *fakeJobLockRepository,
	runner *fakeRunner,
) Service {
	if jobs.list == nil {
		jobs.list = func(context.Context, jobRepo.ListParams) ([]*jobRepo.Job, error) { return nil, nil }
	}
	if jobs.count == nil {
		jobs.count = func(context.Context, jobRepo.ListParams) (int, error) { return 0, nil }
	}
	if jobs.findByID == nil {
		jobs.findByID = func(context.Context, uuid.UUID) (*jobRepo.Job, error) { return nil, nil }
	}
	if jobs.createRun == nil {
		jobs.createRun = func(context.Context, string, *time.Time) (*jobRepo.Job, error) { return nil, nil }
	}
	if jobs.markDone == nil {
		jobs.markDone = func(context.Context, uuid.UUID) error { return nil }
	}
	if jobs.markFailed == nil {
		jobs.markFailed = func(context.Context, uuid.UUID, string) error { return nil }
	}
	if jobLocks.acquire == nil {
		jobLocks.acquire = func(context.Context, string, time.Duration) (bool, error) { return false, nil }
	}
	if jobLocks.isLocked == nil {
		jobLocks.isLocked = func(context.Context, string) (bool, error) { return false, nil }
	}
	if jobLocks.listActive == nil {
		jobLocks.listActive = func(context.Context) ([]*jobLockRepo.Lock, error) { return nil, nil }
	}
	if jobLocks.refresh == nil {
		jobLocks.refresh = func(context.Context, string, time.Duration) error { return nil }
	}
	if jobLocks.release == nil {
		jobLocks.release = func(context.Context, string) error { return nil }
	}
	if runner.start == nil {
		runner.start = func(string, *string, *uuid.UUID) error { return nil }
	}

	logg := logger.MustInit("test")

	return NewService(
		config.PaginationConfig{EmptyPage: 0, DefaultPage: 1, DefaultPageSize: 20, MaxPageSize: 100},
		jobs,
		jobLocks,
		runner,
		logg,
	)
}
