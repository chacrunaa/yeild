package template

import (
	"context"

	cfgconst "template-service/internal/constants/business/runtime"
	"template-service/internal/constants/business/runtime/enums/domain/jobs"
	"template-service/internal/constants/business/runtime/message"
	com "template-service/internal/constants/technical"

	appcore "template-service/internal"
	config "template-service/internal/bootstrap/data"
	"template-service/internal/bootstrap/loaders"
	notificationdomains "template-service/internal/infrastructure/integration/outbound/domains/notification"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/jobs/domains"
	runtimejobsvc "template-service/internal/service/runtime/job"
	outboxSvc "template-service/internal/service/runtime/outbox"

	"github.com/google/uuid"
)

// Job is the template's reference dispatch job.
//
// It demonstrates the full lifecycle of a complex background job: initializing
// the app container, reading runtime.outbox in batches, delivery through the
// notification port, retries/maxAttempts, metrics, and panic recovery. This is a
// model for dispatch jobs of real domains (in particular — for the notification domain,
// which must close the Notify port).
type Job struct {
	name         string
	logg         *logger.Logger
	shutdown     func(context.Context) error
	notification *notificationdomains.Container
	outbox       outboxSvc.Service
	runtimeJobs  runtimejobsvc.Service
	runtimeJobID *uuid.UUID
	batchSize    int
	maxAttempts  int
}

// NewJob assembles a Job with all subprocess dependencies via the app container.
func NewJob(ctx context.Context, cfg config.Config, logg *logger.Logger) (domains.Job, error) {
	appContainer, appShutdown := appcore.InitApp(ctx, cfg)

	runtimeJobID, err := loaders.ResolveRuntimeJobIDFromEnv()
	if err != nil {
		return nil, err
	}

	batchSize := cfg.Jobs.Template.BatchSize
	if batchSize <= 0 {
		batchSize = cfgconst.DefaultTemplateBatchSize
	}

	maxAttempts := cfg.Jobs.Template.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = cfgconst.DefaultTemplateMaxAttempts
	}

	return &Job{
		name:         string(jobs.JobNameTemplate),
		logg:         logg,
		shutdown:     appShutdown,
		notification: appContainer.Transport().Outbound().Notification(),
		outbox:       appContainer.Services().Runtime().Outbox(),
		runtimeJobs:  appContainer.Services().Runtime().Job(),
		runtimeJobID: runtimeJobID,
		batchSize:    batchSize,
		maxAttempts:  maxAttempts,
	}, nil
}

func (j *Job) Run(ctx context.Context) error {
	return j.run(ctx)
}

func (j *Job) Close(context.Context) error {
	j.logg.AppInfo(message.JobShutdownStarted, com.JobName, j.name)
	if j.shutdown != nil {
		if err := j.shutdown(context.Background()); err != nil {
			return err
		}
	}
	j.logg.AppInfo(message.JobShutdownFinished, com.JobName, j.name)
	return nil
}
