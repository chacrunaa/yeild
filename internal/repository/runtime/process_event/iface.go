package process_event

import (
	"context"

	"github.com/google/uuid"
)

// Repository is responsible for deduplication of Kafka events.
// Used to ensure idempotency of consumers.
type Repository interface {

	// TryInsert attempts to record an event as processed.
	TryInsert(ctx context.Context, consumerName string, eventID uuid.UUID) (bool, error)
}
