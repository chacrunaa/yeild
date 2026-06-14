package jobs

import (
	"template-service/internal/constants/business/runtime"
	"time"
)

// RuntimeJobType defines a supported background job type of the runtime layer.
type RuntimeJobType string

const (
	// RuntimeJobTypeTemplate — the reference dispatch job.
	RuntimeJobTypeTemplate RuntimeJobType = RuntimeJobType(JobNameTemplate)
)

// RuntimeJobExecution holds the technical execution parameters of a background job.
type RuntimeJobExecution struct {
	LockTTL           time.Duration // LockTTL — lifetime of job_lock for a single run.
	HeartbeatInterval time.Duration // HeartbeatInterval — interval for extending the lock on long-running jobs.
}

// RuntimeJobDefinition combines runtime job metadata into a single structure.
type RuntimeJobDefinition struct {
	CommandPath string
	Execution   RuntimeJobExecution
}

// runtimeJobDefinitions — registry of known runtime jobs. New jobs
// are added here following the template example.
var runtimeJobDefinitions = map[RuntimeJobType]RuntimeJobDefinition{
	RuntimeJobTypeTemplate: {
		CommandPath: runtime.JobCmdTemplate,
		Execution: RuntimeJobExecution{
			LockTTL:           runtime.JobLockTTLTemplate,
			HeartbeatInterval: runtime.JobDefaultHeartbeatInterval,
		},
	},
}

// IsKnown checks that the job type is supported by the runtime API.
func (t RuntimeJobType) IsKnown() bool {
	_, ok := runtimeJobDefinitions[t]
	return ok
}

// Definition returns the runtime job metadata.
func (t RuntimeJobType) Definition() (RuntimeJobDefinition, bool) {
	def, ok := runtimeJobDefinitions[t]
	return def, ok
}

// Execution returns the runtime execution parameters of the job.
func (t RuntimeJobType) Execution() RuntimeJobExecution {
	if def, ok := runtimeJobDefinitions[t]; ok {
		return def.Execution
	}
	return RuntimeJobExecution{LockTTL: runtime.JobDefaultTimeout}
}

// CommandPath returns the go entrypoint of the runtime job.
func (t RuntimeJobType) CommandPath() (string, bool) {
	def, ok := runtimeJobDefinitions[t]
	if !ok {
		return "", false
	}
	return def.CommandPath, true
}

// Timeout returns the overall timeout of the job process, taking lock TTL into account.
func (e RuntimeJobExecution) Timeout() time.Duration {
	if e.LockTTL > runtime.JobDefaultTimeout {
		return e.LockTTL
	}
	return runtime.JobDefaultTimeout
}
