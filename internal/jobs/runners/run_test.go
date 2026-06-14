package runners

import (
	"context"
	jobs2 "template-service/internal/constants/business/runtime/enums/domain/jobs"
	"errors"
	"testing"
	"time"

	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/jobs/domains"
	runtimeRepo "template-service/internal/repository/runtime"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRunJobRepository struct {
	createRun       func(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error)
	markCompletedFn func(ctx context.Context, jobID uuid.UUID) error
	markFailedFn    func(ctx context.Context, jobID uuid.UUID, errorMessage string) error
}

func (f *fakeRunJobRepository) List(context.Context, jobRepo.ListParams) ([]*jobRepo.Job, error) {
	return nil, nil
}

func (f *fakeRunJobRepository) Count(context.Context, jobRepo.ListParams) (int, error) {
	return 0, nil
}

func (f *fakeRunJobRepository) FindByID(context.Context, uuid.UUID) (*jobRepo.Job, error) {
	return nil, errors.New("unexpected find")
}

func (f *fakeRunJobRepository) CreateRunning(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error) {
	return f.createRun(ctx, jobType, targetDate)
}

func (f *fakeRunJobRepository) MarkCompleted(ctx context.Context, jobID uuid.UUID) error {
	return f.markCompletedFn(ctx, jobID)
}

func (f *fakeRunJobRepository) MarkFailed(ctx context.Context, jobID uuid.UUID, errorMessage string) error {
	return f.markFailedFn(ctx, jobID, errorMessage)
}
func (f *fakeRunJobRepository) UpdateMetrics(context.Context, uuid.UUID, int, int) error {
	return nil
}

type fakeRunJobLockRepository struct {
	acquireFn func(ctx context.Context, jobType string, ttl time.Duration) (bool, error)
	releaseFn func(ctx context.Context, jobType string) error
}

func (f *fakeRunJobLockRepository) Acquire(ctx context.Context, jobType string, ttl time.Duration) (bool, error) {
	return f.acquireFn(ctx, jobType, ttl)
}

func (f *fakeRunJobLockRepository) IsLocked(context.Context, string) (bool, error) {
	return false, nil
}

func (f *fakeRunJobLockRepository) ListActive(context.Context) ([]*jobLockRepo.Lock, error) {
	return nil, nil
}

func (f *fakeRunJobLockRepository) Refresh(context.Context, string, time.Duration) error {
	return nil
}

func (f *fakeRunJobLockRepository) Release(ctx context.Context, jobType string) error {
	return f.releaseFn(ctx, jobType)
}

type fakeRunProcessEventRepository struct{}

func (f *fakeRunProcessEventRepository) TryInsert(context.Context, string, uuid.UUID) (bool, error) {
	return true, nil
}

type fakeRunExecutor struct {
	runtime    *runtimeRepo.Container
	logg       *logger.Logger
	cfg        *config.Config
	execution  jobs2.RuntimeJobExecution
	shutdownFn func(ctx context.Context) error
}

func (f *fakeRunExecutor) Runtime() *runtimeRepo.Container {
	return f.runtime
}

func (f *fakeRunExecutor) Logger() *logger.Logger {
	return f.logg
}

func (f *fakeRunExecutor) Config() *config.Config {
	return f.cfg
}

func (f *fakeRunExecutor) Execution() jobs2.RuntimeJobExecution {
	return f.execution
}

func (f *fakeRunExecutor) Shutdown(ctx context.Context) error {
	if f.shutdownFn == nil {
		return nil
	}

	return f.shutdownFn(ctx)
}

type fakeDomainJob struct {
	runFn   func(ctx context.Context) error
	closeFn func(ctx context.Context) error
}

func (f *fakeDomainJob) Run(ctx context.Context) error {
	return f.runFn(ctx)
}

func (f *fakeDomainJob) Close(ctx context.Context) error {
	if f.closeFn == nil {
		return nil
	}

	return f.closeFn(ctx)
}

func newFakeRunExecutor(jobRepo jobRepo.Repository, jobLockRepo jobLockRepo.Repository) Executor {
	return &fakeRunExecutor{
		runtime: runtimeRepo.NewContainer(
			jobRepo,
			jobLockRepo,
			&fakeRunProcessEventRepository{},
			nil,
			nil,
		),
		logg:      logger.MustInit("test"),
		cfg:       &config.Config{},
		execution: jobs2.RuntimeJobExecution{LockTTL: time.Minute},
	}
}

func TestRunJob_WhenJobRunFails_MarksRunFailedAndReturnsNonZero(t *testing.T) {
	jobID := uuid.New()
	var markedFailedMessage string
	released := false

	executor := newFakeRunExecutor(
		&fakeRunJobRepository{
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
			},
			markCompletedFn: func(context.Context, uuid.UUID) error {
				return nil
			},
			markFailedFn: func(_ context.Context, _ uuid.UUID, message string) error {
				markedFailedMessage = message
				return nil
			},
		},
		&fakeRunJobLockRepository{
			acquireFn: func(context.Context, string, time.Duration) (bool, error) { return true, nil },
			releaseFn: func(context.Context, string) error {
				released = true
				return nil
			},
		},
	)

	exitCode := RunJob(executor, string(jobs2.JobNameTemplate), func(context.Context, config.Config, *logger.Logger) (domains.Job, error) {
		return &fakeDomainJob{
			runFn: func(context.Context) error {
				return errors.New("run failed")
			},
		}, nil
	})

	assert.Equal(t, 1, exitCode)
	assert.Equal(t, "run failed", markedFailedMessage)
	assert.True(t, released)
}

func TestRunJob_WhenInitFails_MarksRunFailedAndReturnsNonZero(t *testing.T) {
	jobID := uuid.New()
	var markedFailedMessage string

	executor := newFakeRunExecutor(
		&fakeRunJobRepository{
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
			},
			markCompletedFn: func(context.Context, uuid.UUID) error {
				return nil
			},
			markFailedFn: func(_ context.Context, _ uuid.UUID, message string) error {
				markedFailedMessage = message
				return nil
			},
		},
		&fakeRunJobLockRepository{
			acquireFn: func(context.Context, string, time.Duration) (bool, error) { return true, nil },
			releaseFn: func(context.Context, string) error { return nil },
		},
	)

	exitCode := RunJob(executor, string(jobs2.JobNameTemplate), func(context.Context, config.Config, *logger.Logger) (domains.Job, error) {
		return nil, errors.New("init failed")
	})

	assert.Equal(t, 1, exitCode)
	assert.Equal(t, "init failed", markedFailedMessage)
}

func TestRunJob_WhenJobPanics_RecoversAndMarksRunFailed(t *testing.T) {
	jobID := uuid.New()
	var markedFailedMessage string

	executor := newFakeRunExecutor(
		&fakeRunJobRepository{
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
			},
			markCompletedFn: func(context.Context, uuid.UUID) error {
				return nil
			},
			markFailedFn: func(_ context.Context, _ uuid.UUID, message string) error {
				markedFailedMessage = message
				return nil
			},
		},
		&fakeRunJobLockRepository{
			acquireFn: func(context.Context, string, time.Duration) (bool, error) { return true, nil },
			releaseFn: func(context.Context, string) error { return nil },
		},
	)

	exitCode := RunJob(executor, string(jobs2.JobNameTemplate), func(context.Context, config.Config, *logger.Logger) (domains.Job, error) {
		return &fakeDomainJob{
			runFn: func(context.Context) error {
				panic("boom")
			},
		}, nil
	})

	assert.Equal(t, 1, exitCode)
	require.Contains(t, markedFailedMessage, "panic recovered: boom")
}

func TestRunJob_WhenJobSucceeds_MarksRunCompleted(t *testing.T) {
	jobID := uuid.New()
	completedJobID := uuid.Nil

	executor := newFakeRunExecutor(
		&fakeRunJobRepository{
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
			},
			markCompletedFn: func(_ context.Context, id uuid.UUID) error {
				completedJobID = id
				return nil
			},
			markFailedFn: func(context.Context, uuid.UUID, string) error {
				return errors.New("unexpected mark failed")
			},
		},
		&fakeRunJobLockRepository{
			acquireFn: func(context.Context, string, time.Duration) (bool, error) { return true, nil },
			releaseFn: func(context.Context, string) error { return nil },
		},
	)

	exitCode := RunJob(executor, string(jobs2.JobNameTemplate), func(context.Context, config.Config, *logger.Logger) (domains.Job, error) {
		return &fakeDomainJob{
			runFn: func(context.Context) error { return nil },
		}, nil
	})

	assert.Equal(t, 0, exitCode)
	assert.Equal(t, jobID, completedJobID)
}
