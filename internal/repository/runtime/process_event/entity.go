package process_event

import "github.com/google/uuid"

// ProcessedEvent represents the fact that a Kafka event was processed
// by a specific consumer. Used to ensure idempotent processing
// (deduplication).
type ProcessedEvent struct {
	ConsumerName string    `db:"consumer_name"` // ConsumerName is the consumer's name (users, teams, users_teams, etc.).
	EventID      uuid.UUID `db:"event_id"`      // EventID is the identifier of the processed Kafka event.
}
