package runtimemapper

import (
	outboxtypes "template-service/internal/infrastructure/integration/inbound/http/dto/runtime"
	"encoding/json"

	runtimeenums "template-service/internal/constants/business/runtime/enums/domain"
	runtimedto "template-service/internal/infrastructure/integration/outbound/domains/runtime/dto"
	outboxRepo "template-service/internal/repository/runtime/outbox"

	"github.com/google/uuid"
)

// ToPublishOutboxEventRequest assembles the outbound request to publish an event into runtime.outbox.
func ToPublishOutboxEventRequest(
	eventType runtimeenums.OutboxEventType,
	payload json.RawMessage,
) *runtimedto.PublishOutboxEventRequest {
	return &runtimedto.PublishOutboxEventRequest{
		EventType: string(eventType),
		Channel:   nil,
		Target:    nil,
		Payload:   payload,
	}
}

// ToOutboxInsertRequest converts the outbound publish request into a service InsertRequest.
func ToOutboxInsertRequest(req *runtimedto.PublishOutboxEventRequest) *outboxtypes.InsertRequest {
	return &outboxtypes.InsertRequest{
		EventType: req.EventType,
		Channel:   req.Channel,
		Target:    req.Target,
		Payload:   req.Payload,
	}
}

// ToNewEvent converts a service-level insert request into a repository entity.
func ToNewEvent(id uuid.UUID, req *outboxtypes.InsertRequest) *outboxRepo.NewEvent {
	return &outboxRepo.NewEvent{
		ID:        id,
		EventType: req.EventType,
		Channel:   req.Channel,
		Target:    req.Target,
		Payload:   req.Payload,
	}
}

// ToPendingEvent converts a repository pending event into a service-level DTO.
func ToPendingEvent(e *outboxRepo.PendingEvent) *outboxtypes.PendingEvent {
	return &outboxtypes.PendingEvent{
		ID:        e.ID,
		EventType: e.EventType,
		Payload:   e.Payload,
		Attempt:   e.Attempt,
	}
}
