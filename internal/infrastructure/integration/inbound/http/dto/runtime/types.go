package runtime

import (
	"encoding/json"

	"github.com/google/uuid"
)

// InsertRequest describes the data for writing a new event into runtime.outbox.
type InsertRequest struct {
	EventType string
	Channel   *string
	Target    *string
	Payload   json.RawMessage
}

// PendingEvent is the service-DTO projection of runtime.outbox for selecting records to deliver.
type PendingEvent struct {
	ID        uuid.UUID       // ID is the outbox record identifier.
	EventType string          // EventType is the logical event type.
	Payload   json.RawMessage // Payload is the event payload in JSON.
	Attempt   int             // Attempt is the number of delivery attempts already made.
}
