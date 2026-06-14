package idempotency_key

import (
	"context"
	"time"
)

// Service describes the contract for working with runtime.idempotency_key.
// The current runtime service handles housekeeping of generic REST idempotency entries,
// rather than serving cached domain results for advertising commands.
type Service interface {
	// DeleteExpired deletes keys with expires_at <= before.
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}
