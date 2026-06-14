package joblock

import (
	"context"
	"time"
)

// Repository describes access to active background job locks.
type Repository interface {
	// Acquire tries to acquire the lock for job_type for the specified TTL.
	Acquire(ctx context.Context, jobType string, ttl time.Duration) (bool, error)

	// IsLocked returns true if an active lock currently exists for job_type.
	IsLocked(ctx context.Context, jobType string) (bool, error)

	// ListActive returns all lock records that have not yet expired.
	ListActive(ctx context.Context) ([]*Lock, error)

	// Refresh extends the lease of an existing lock for a new TTL.
	Refresh(ctx context.Context, jobType string, ttl time.Duration) error

	// Release releases the lock of a specific background job.
	Release(ctx context.Context, jobType string) error
}
