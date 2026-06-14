package outbox

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository describes access to the runtime.outbox table — the transactional outbox
// of domain fact records for delivery to the notifications service.
type Repository interface {
	// Insert adds a new event with the pending status.
	Insert(ctx context.Context, event *NewEvent) error

	// ListPending returns up to limit pending records with SKIP LOCKED locking.
	ListPending(ctx context.Context, limit int) ([]*PendingEvent, error)

	// MarkSent transitions the record to the sent status.
	MarkSent(ctx context.Context, id uuid.UUID) error

	// MarkFailed increments attempt and records the error text.
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error

	// DeleteOlderThan removes records of the given status older than before; returns the number deleted.
	DeleteOlderThan(ctx context.Context, status string, before time.Time) (int64, error)
}
