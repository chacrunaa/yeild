package runners

import (
	"context"
	jobs2 "template-service/internal/constants/business/runtime/enums/domain/jobs"
	cfgconst "template-service/internal/constants/technical/config"
	"errors"
	"testing"
	"time"

	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/logger"
	runtimeRepo "template-service/internal/repository/runtime"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeProcessJobRepository struct {
	findByID   func(ctx context.Context, jobID uuid.UUID) (*jobRepo.Job, error)
	createRun  func(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error)
	markDone   func(ctx context.Context, jobID uuid.UUID) error
	markFailed func(ctx context.Context, jobID uuid.UUID, errorMessage string) error
}

func (f *fakeProcessJobRepository) List(context.Context, jobRepo.ListParams) ([]*jobRepo.Job, error) {
	return nil, nil
}
func (f *fakeProcessJobRepository) Count(context.Context, jobRepo.ListParams) (int, error) {
	return 0, nil
}
func (f *fakeProcessJobRepository) FindByID(ctx context.Context, jobID uuid.UUID) (*jobRepo.Job, error) {
	return f.findByID(ctx, jobID)
}
func (f *fakeProcessJobRepository) CreateRunning(ctx context.Context, jobType string, targetDate *time.Time) (*jobRepo.Job, error) {
	return f.createRun(ctx, jobType, targetDate)
}
func (f *fakeProcessJobRepository) MarkCompleted(ctx context.Context, jobID uuid.UUID) error {
	return f.markDone(ctx, jobID)
}
func (f *fakeProcessJobRepository) MarkFailed(ctx context.Context, jobID uuid.UUID, errorMessage string) error {
	return f.markFailed(ctx, jobID, errorMessage)
}
func (f *fakeProcessJobRepository) UpdateMetrics(context.Context, uuid.UUID, int, int) error {
	return nil
}

type fakeProcessJobLockRepository struct {
	acquire func(ctx context.Context, jobType string, ttl time.Duration) (bool, error)
	refresh func(ctx context.Context, jobType string, ttl time.Duration) error
	release func(ctx context.Context, jobType string) error
}

func (f *fakeProcessJobLockRepository) Acquire(ctx context.Context, jobType string, ttl time.Duration) (bool, error) {
	return f.acquire(ctx, jobType, ttl)
}
func (f *fakeProcessJobLockRepository) IsLocked(context.Context, string) (bool, error) {
	return false, nil
}
func (f *fakeProcessJobLockRepository) ListActive(context.Context) ([]*jobLockRepo.Lock, error) {
	return nil, nil
}
func (f *fakeProcessJobLockRepository) Refresh(ctx context.Context, jobType string, ttl time.Duration) error {
	return f.refresh(ctx, jobType, ttl)
}
func (f *fakeProcessJobLockRepository) Release(ctx context.Context, jobType string) error {
	return f.release(ctx, jobType)
}

type fakeProcessEventRepository struct{}

func (f *fakeProcessEventRepository) TryInsert(context.Context, string, uuid.UUID) (bool, error) {
	return true, nil
}

type fakeProcessExecutor struct {
	runtime    *runtimeRepo.Container
	logg       *logger.Logger
	cfg        *config.Config
	execution  jobs2.RuntimeJobExecution
	shutdownFn func(ctx context.Context) error
}

func (f *fakeProcessExecutor) Runtime() *runtimeRepo.Container {
	return f.runtime
}

func (f *fakeProcessExecutor) Logger() *logger.Logger {
	return f.logg
}

func (f *fakeProcessExecutor) Config() *config.Config {
	return f.cfg
}

func (f *fakeProcessExecutor) Execution() jobs2.RuntimeJobExecution {
	return f.execution
}

func (f *fakeProcessExecutor) Shutdown(ctx context.Context) error {
	if f.shutdownFn == nil {
		return nil
	}

	return f.shutdownFn(ctx)
}

func newFakeProcessExecutor(jobRepo jobRepo.Repository, jobLockRepo jobLockRepo.Repository, execution jobs2.RuntimeJobExecution) Executor {
	return &fakeProcessExecutor{
		runtime:   runtimeRepo.NewContainer(jobRepo, jobLockRepo, &fakeProcessEventRepository{}, nil, nil),
		logg:      logger.MustInit("test"),
		cfg:       &config.Config{},
		execution: execution,
	}
}

func TestResolveProcessRun_UsesExistingJobID(t *testing.T) {
	jobID := uuid.New()
	repo := &fakeProcessJobRepository{
		findByID: func(context.Context, uuid.UUID) (*jobRepo.Job, error) {
			return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
		},
		createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
			return nil, errors.New("unexpected create")
		},
		markDone:   func(context.Context, uuid.UUID) error { return nil },
		markFailed: func(context.Context, uuid.UUID, string) error { return nil },
	}

	run, err := resolveProcessRun(context.Background(), repo, string(jobs2.JobNameTemplate), &jobID)

	require.NoError(t, err)
	require.NotNil(t, run)
	assert.Equal(t, jobID, run.ID)
}

func TestStartRun_WithHeartbeat_RefreshesLock(t *testing.T) {
	t.Setenv(cfgconst.RuntimeJobIDEnvKey, "")

	jobID := uuid.New()
	refreshCh := make(chan time.Duration, 1)

	executor := newFakeProcessExecutor(
		&fakeProcessJobRepository{
			findByID: func(context.Context, uuid.UUID) (*jobRepo.Job, error) {
				return nil, errors.New("unexpected find")
			},
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
			},
			markDone:   func(context.Context, uuid.UUID) error { return nil },
			markFailed: func(context.Context, uuid.UUID, string) error { return nil },
		},
		&fakeProcessJobLockRepository{
			acquire: func(context.Context, string, time.Duration) (bool, error) { return true, nil },
			refresh: func(_ context.Context, _ string, ttl time.Duration) error {
				select {
				case refreshCh <- ttl:
				default:
				}

				return nil
			},
			release: func(context.Context, string) error { return nil },
		},
		jobs2.RuntimeJobExecution{
			LockTTL:           time.Hour,
			HeartbeatInterval: 10 * time.Millisecond,
		},
	)

	run, stopHeartbeat, err := startRun(context.Background(), executor, string(jobs2.JobNameTemplate))
	require.NoError(t, err)
	require.NotNil(t, run)
	require.NotNil(t, stopHeartbeat)

	select {
	case ttl := <-refreshCh:
		assert.Equal(t, time.Hour, ttl)
	case <-time.After(250 * time.Millisecond):
		t.Fatal("expected heartbeat refresh call")
	}

	stopHeartbeat()
}

func TestStartRun_WithExternalJobIDAndHeldLock_MarksRunFailed(t *testing.T) {
	jobID := uuid.New()
	t.Setenv(cfgconst.RuntimeJobIDEnvKey, jobID.String())

	var failedJobID uuid.UUID
	var failedMessage string

	executor := newFakeProcessExecutor(
		&fakeProcessJobRepository{
			findByID: func(context.Context, uuid.UUID) (*jobRepo.Job, error) {
				return nil, errors.New("unexpected find")
			},
			createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
				return nil, errors.New("unexpected create")
			},
			markDone: func(context.Context, uuid.UUID) error { return nil },
			markFailed: func(_ context.Context, id uuid.UUID, message string) error {
				failedJobID = id
				failedMessage = message
				return nil
			},
		},
		&fakeProcessJobLockRepository{
			acquire: func(context.Context, string, time.Duration) (bool, error) { return false, nil },
			refresh: func(context.Context, string, time.Duration) error { return nil },
			release: func(context.Context, string) error { return nil },
		},
		jobs2.RuntimeJobExecution{LockTTL: time.Hour},
	)

	run, stopHeartbeat, err := startRun(context.Background(), executor, string(jobs2.JobNameTemplate))

	require.Error(t, err)
	assert.Nil(t, run)
	assert.Nil(t, stopHeartbeat)
	assert.Equal(t, jobID, failedJobID)
	assert.Equal(t, "job lock is already held", failedMessage)
}

func TestResolveProcessRun_CreatesRunWithoutExternalID(t *testing.T) {
	jobID := uuid.New()
	repo := &fakeProcessJobRepository{
		findByID: func(context.Context, uuid.UUID) (*jobRepo.Job, error) { return nil, errors.New("unexpected find") },
		createRun: func(context.Context, string, *time.Time) (*jobRepo.Job, error) {
			return &jobRepo.Job{ID: jobID, JobType: string(jobs2.JobNameTemplate), Status: "running"}, nil
		},
		markDone:   func(context.Context, uuid.UUID) error { return nil },
		markFailed: func(context.Context, uuid.UUID, string) error { return nil },
	}

	run, err := resolveProcessRun(context.Background(), repo, string(jobs2.JobNameTemplate), nil)

	require.NoError(t, err)
	require.NotNil(t, run)
	assert.Equal(t, jobID, run.ID)
}
