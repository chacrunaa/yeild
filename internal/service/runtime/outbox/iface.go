package outbox

import (
	"context"
	"time"

	runtimedto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime"

	"github.com/google/uuid"
)

// Service describes the contract for working with runtime.outbox.
type Service interface {
	// Insert adds a new event with status pending; returns the record ID.
	Insert(ctx context.Context, req *runtimedto.InsertRequest) (uuid.UUID, error)

	// ListPending returns up to limit pending records for delivery retry.
	ListPending(ctx context.Context, limit int) ([]*runtimedto.PendingEvent, error)

	// MarkSent transitions the record to status sent.
	MarkSent(ctx context.Context, id uuid.UUID) error

	// MarkFailed increments attempt and records the error text.
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error

	// DeleteOlderThan deletes records of the given status older than the provided point in time.
	// Returns the number of deleted records.
	DeleteOlderThan(ctx context.Context, status string, before time.Time) (int64, error)
}
