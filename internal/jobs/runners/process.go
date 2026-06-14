package runners

import (
	"context"
	msg "template-service/internal/constants/business/runtime/message"
	com "template-service/internal/constants/technical"
	"fmt"
	"time"

	"template-service/internal/bootstrap/loaders"
	jobRepo "template-service/internal/repository/runtime/job"

	"github.com/google/uuid"
)

func startRun(ctx context.Context, executor Executor, name string) (*jobRepo.Job, context.CancelFunc, error) {
	existingJobID, err := loaders.ResolveRuntimeJobIDFromEnv()
	if err != nil {
		return nil, nil, err
	}

	locked, err := executor.Runtime().JobLock().Acquire(ctx, name, executor.Execution().LockTTL)
	if err != nil {
		return nil, nil, err
	}
	if !locked {
		if existingJobID != nil {
			_ = executor.Runtime().Job().MarkFailed(context.Background(), *existingJobID, "job lock is already held")
			return nil, nil, fmt.Errorf("job lock for %s is already held", name)
		}

		executor.Logger().AppInfo("Background job skipped: job_lock is active", com.JobName, name)
		return nil, nil, nil
	}

	run, err := resolveProcessRun(ctx, executor.Runtime().Job(), name, existingJobID)
	if err != nil {
		_ = executor.Runtime().JobLock().Release(context.Background(), name)
		return nil, nil, err
	}

	stopHeartbeat := func() {}
	if executor.Execution().HeartbeatInterval > 0 {
		stopHeartbeat = startLockHeartbeat(executor, name)
	}

	return run, stopHeartbeat, nil
}

func markRunFailed(ctx context.Context, executor Executor, name string, jobID uuid.UUID, err error) {
	if err == nil {
		return
	}

	if markErr := executor.Runtime().Job().MarkFailed(ctx, jobID, err.Error()); markErr != nil {
		executor.Logger().AppError("Failed to mark runtime.job as failed", markErr, "job_id", jobID, com.JobName, name)
	}
}

func markRunCompleted(ctx context.Context, executor Executor, jobID uuid.UUID) error {
	return executor.Runtime().Job().MarkCompleted(ctx, jobID)
}

func finishRun(ctx context.Context, executor Executor, name string, stopHeartbeat context.CancelFunc) error {
	stopHeartbeat()
	return executor.Runtime().JobLock().Release(ctx, name)
}

func resolveProcessRun(ctx context.Context, jobs jobRepo.Repository, name string, existingJobID *uuid.UUID) (*jobRepo.Job, error) {
	if existingJobID == nil {
		return jobs.CreateRunning(ctx, name, nil)
	}

	run, err := jobs.FindByID(ctx, *existingJobID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, fmt.Errorf("runtime.job %s not found", existingJobID.String())
	}
	if run.JobType != name {
		return nil, fmt.Errorf("runtime.job %s belongs to %s, expected %s", existingJobID.String(), run.JobType, name)
	}

	return run, nil
}

func startLockHeartbeat(executor Executor, name string) context.CancelFunc {
	heartbeatCtx, cancel := context.WithCancel(context.Background())
	interval := executor.Execution().HeartbeatInterval
	lockTTL := executor.Execution().LockTTL

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-heartbeatCtx.Done():
				return
			case <-ticker.C:
				if err := executor.Runtime().JobLock().Refresh(context.Background(), name, lockTTL); err != nil {
					executor.Logger().AppError(msg.JobLogLockCheckFailed, err, com.JobName, name)
					continue
				}

				executor.Logger().AppInfo("Extended job_lock for background job", com.JobName, name)
			}
		}
	}()

	return cancel
}
