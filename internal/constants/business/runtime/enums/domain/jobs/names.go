package jobs

// JobName defines the canonical name of a background job or worker.
type JobName string

const (
	// JobNameTemplate — the reference template dispatch job.
	JobNameTemplate JobName = "template"
)
