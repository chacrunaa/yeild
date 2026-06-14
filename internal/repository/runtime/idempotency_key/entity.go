package idempotency_key

import (
	"time"

	"github.com/google/uuid"
)

// Entry is a record of the generic runtime store of idempotency keys for REST handlers.
// It stores scope, actor, request hash, expires_at, and an optional resource_id.
// This mechanism is not intended for cached command result payload advertising use cases.
type Entry struct {
	Scope       string     `db:"scope"`        // Scope is the scope of the idempotency key (for example, a resource name).
	Key         string     `db:"key"`          // Key is the idempotency key value from the request header.
	ActorID     uuid.UUID  `db:"actor_id"`     // ActorID is the identifier of the user who made the request.
	ResourceID  *uuid.UUID `db:"resource_id"`  // ResourceID is the identifier of the created resource (nil if not yet created).
	RequestHash []byte     `db:"request_hash"` // RequestHash is the hash of the request body used to verify that retries match.
	CreatedAt   time.Time  `db:"created_at"`   // CreatedAt is the date and time the key record was created.
	ExpiresAt   time.Time  `db:"expires_at"`   // ExpiresAt is the date and time the key expires.
}
