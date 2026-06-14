package business

// OutboxStatus — status of a runtime.outbox record.
type OutboxStatus string

const (
	// OutboxStatusPending — the record is awaiting delivery (or a retry after a failed attempt).
	OutboxStatusPending OutboxStatus = "pending"
	// OutboxStatusSent — the record was successfully delivered by the consumer (the notification domain).
	OutboxStatusSent OutboxStatus = "sent"
	// OutboxStatusFailed — the record has exhausted its delivery attempts and is no longer retried.
	OutboxStatusFailed OutboxStatus = "failed"
)

// OutboxChannel — the delivery channel of a message through the dispatch worker.
// The specific set of channels is defined by domain notification (implemented separately).
// Producer domains don't need to fill in the channel — that's the consumer's delivery responsibility.
type OutboxChannel string

// OutboxEventType — logical event type of runtime.outbox.
//
// The value is produced by the producer in the format "<domain>.<aggregate>.<event>".
// Below is the only example from the reference domain example; real domains
// add their own types alongside it, without changing the outbox infrastructure.
type OutboxEventType string

const (
	// OutboxEventExampleItemCreated — example event: an example.Item entity was created.
	OutboxEventExampleItemCreated OutboxEventType = "example.item.created"
)
