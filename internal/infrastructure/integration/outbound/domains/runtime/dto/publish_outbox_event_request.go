package runtimedto

import "encoding/json"

// PublishOutboxEventRequest describes the data for publishing an event to runtime.outbox.
// Channel and Target are nullable: nil = the consumer resolves the channel/recipient from event_type + payload.
type PublishOutboxEventRequest struct {
	EventType string          // EventType is the type of the published event.
	Channel   *string         // Channel is the delivery channel; nil — the consumer resolves it from event_type.
	Target    *string         // Target is the recipient; nil — the consumer resolves it from event_type and payload.
	Payload   json.RawMessage // Payload is arbitrary event data in JSON format.
}
