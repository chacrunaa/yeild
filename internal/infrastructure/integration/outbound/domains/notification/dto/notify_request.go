package notificationdto

import "encoding/json"

// NotifyRequest is a generic request to deliver a notification.
//
// This is the notification port contract: producers (domains, dispatch-job) build
// a NotifyRequest from their own facts without knowing how exactly the notification
// will be delivered. The concrete channel/recipient fields and templates are
// determined by the implementing notification domain.
type NotifyRequest struct {
	EventType string          // EventType is the logical event type ("<domain>.<aggregate>.<event>").
	Target    *string         // Target is the recipient; nil is resolved by the implementation from event_type/payload.
	Payload   json.RawMessage // Payload is the event data in JSON format.
}
