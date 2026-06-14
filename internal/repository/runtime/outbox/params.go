package outbox

import (
	"encoding/json"

	"github.com/google/uuid"
)

// NewEvent is the insert-side DTO for writing a new record into runtime.outbox with the pending status.
type NewEvent struct {
	ID        uuid.UUID       `db:"id"`         // ID is the outbox record identifier, generated in the service layer.
	EventType string          `db:"event_type"` // EventType is the logical event type.
	Channel   *string         `db:"channel"`    // Channel is the delivery channel, nullable.
	Target    *string         `db:"target"`     // Target is the recipient address, nullable.
	Payload   json.RawMessage `db:"payload"`    // Payload is the event payload in JSON.
}

// PendingEvent is the read-side projection of runtime.outbox for selecting records to deliver.
type PendingEvent struct {
	ID        uuid.UUID       `db:"id"`         // ID is the outbox record identifier.
	EventType string          `db:"event_type"` // EventType is the logical event type.
	Payload   json.RawMessage `db:"payload"`    // Payload is the event payload in JSON.
	Attempt   int             `db:"attempt"`    // Attempt is the number of delivery attempts already made.
}
