package runners

import (
	"context"
	"template-service/internal/constants/business/runtime/message"
	com "template-service/internal/constants/technical"
	"fmt"
	"time"

	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	"template-service/internal/jobs/domains"
)

// RunJob executes the full lifecycle of a background job.
func RunJob(executor Executor, name string, initFn domains.InitFunc) (exitCode int) {
	logg := executor.Logger()
	execution := executor.Execution()

	ctx, cancel := context.WithTimeout(context.Background(), execution.Timeout())
	defer cancel()
	defer func() {
		if err := executor.Shutdown(context.Background()); err != nil {
			logg.AppError(message.JobShutdownFailed, err, com.JobName, name)
		}
	}()

	start := time.Now()
	logg.AppInfo(message.JobStarted, com.JobName, name, com.StartedAt, start)

	run, stopHeartbeat, err := startRun(ctx, executor, name)
	if err != nil {
		logg.AppError(message.JobInitFailed, err, com.JobName, name, com.LatencyMs, time.Since(start).Milliseconds())
		return 1
	}
	if run == nil {
		return 0
	}

	ctx = contexthttp.SetRequestID(ctx, run.ID.String())
	logg = logg.WithContext(ctx)

	defer func() {
		if closeErr := finishRun(context.Background(), executor, name, stopHeartbeat); closeErr != nil {
			logg.AppError(message.JobShutdownFailed, closeErr, com.JobName, name)
		}
	}()
	defer func() {
		if recovered := recover(); recovered != nil {
			duration := time.Since(start)
			err = fmt.Errorf(message.JobPanicRecoveredFm, recovered)
			markRunFailed(context.Background(), executor, name, run.ID, err)
			logg.AppError(message.JobFailed, err, com.JobName, name, com.LatencyMs, duration.Milliseconds())
			exitCode = 1
		}
	}()

	job, err := initFn(ctx, *executor.Config(), logg)
	if err != nil {
		duration := time.Since(start)
		markRunFailed(context.Background(), executor, name, run.ID, err)
		logg.AppError(message.JobInitFailed, err, com.JobName, name, com.LatencyMs, duration.Milliseconds())
		return 1
	}
	defer func() {
		if closeErr := job.Close(context.Background()); closeErr != nil {
			logg.AppError(message.JobShutdownFailed, closeErr, com.JobName, name)
		}
	}()

	if runErr := job.Run(ctx); runErr != nil {
		duration := time.Since(start)
		markRunFailed(context.Background(), executor, name, run.ID, runErr)
		logg.AppError(message.JobFailed, runErr, com.JobName, name, com.LatencyMs, duration.Milliseconds())
		return 1
	}
	if err := markRunCompleted(ctx, executor, run.ID); err != nil {
		logg.AppError(message.JobFailed, err, com.JobName, name)
		return 1
	}

	duration := time.Since(start)
	logg.AppInfo(message.JobCompleted, com.JobName, name, com.LatencyMs, duration.Milliseconds(), com.CompletedAt, start.Add(duration))

	return 0
}
