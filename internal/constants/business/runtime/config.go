package runtime

import "time"

// Template dispatch job defaults (the reference template job).
const (
	DefaultTemplateBatchSize   = 50
	DefaultTemplateMaxAttempts = 10
)

// JobDefaultTimeout — default timeout for the job process when no explicit LockTTL is set.
const JobDefaultTimeout = 30 * time.Minute

// JobDefaultHeartbeatInterval — default interval for extending the lock on long-running jobs.
const JobDefaultHeartbeatInterval = 15 * time.Minute

// JobLockTTLTemplate — Lock TTL of the reference dispatch job.
const JobLockTTLTemplate = 15 * time.Minute

// DefaultJobMetricsWriteTimeout — timeout for writing job-run metrics to runtime.job.
const DefaultJobMetricsWriteTimeout = 10 * time.Second

// IdempotencyKeyTTL — validity window of the idempotency key for requests.
const IdempotencyKeyTTL = 24 * time.Hour
