package jobs

import (
	"context"

	"template-service/internal/bootstrap"
	"template-service/internal/constants/business/runtime/enums/domain/jobs"
	templatejob "template-service/internal/jobs/domains/template"
	"template-service/internal/jobs/runners"
)

// RunTemplate launches the reference dispatch job template.
//
// Wraps the domain job in the shared lifecycle (runners.RunJob): executor
// initialization, execution, metrics, and graceful shutdown with a process exit code.
func RunTemplate() int {
	return runners.RunJob(
		New(context.Background(), bootstrap.MustLoadConfig(), string(jobs.JobNameTemplate)),
		string(jobs.JobNameTemplate),
		templatejob.NewJob,
	)
}
