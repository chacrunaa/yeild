package joblock

import "time"

// Lock corresponds to an active runtime.job_lock record.
type Lock struct {
	JobType     string    `db:"job_type"`     // JobType is the type of background job the lock is set for.
	LockedUntil time.Time `db:"locked_until"` // LockedUntil is the expiration moment of the active run lock.
}
