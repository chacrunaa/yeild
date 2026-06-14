package exampledto

import "github.com/google/uuid"

// ItemSnapshot is a projection of the example.Item entity for calling domains.
//
// The outbound DTO is deliberately separated from the inbound representation:
// other domains see only the slice of data that example chooses to expose.
type ItemSnapshot struct {
	ID     uuid.UUID // ID is the entity identifier.
	Name   string    // Name is the entity name.
	Status string    // Status is the current status.
}
