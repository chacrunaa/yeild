package idempotency_key

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository is the interface of the generic runtime store of idempotency keys for REST handlers.
// This is a transport/runtime-level mechanism, not a domain command cache of a specific bounded context.
type Repository interface {
	// Get returns a record by (scope, key) or nil, nil if not found/expired.
	Get(ctx context.Context, scope, key string) (*Entry, error)

	// Insert stores the key. On a collision it returns a constraint violation error.
	Insert(ctx context.Context, entry *Entry) error

	// DeleteExpired removes records with an expired expires_at. Returns the number deleted.
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)

	// SetResource binds resource_id to a previously created (scope, key) record of the actor.
	SetResource(ctx context.Context, scope, key string, resourceID uuid.UUID) error
}
