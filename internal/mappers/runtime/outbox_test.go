package runtimemapper

import (
	"encoding/json"
	"testing"

	runtimeenums "template-service/internal/constants/business/runtime/enums/domain"
	runtimedto "template-service/internal/infrastructure/integration/outbound/domains/runtime/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestToPublishOutboxEventRequest verifies assembling the outbound request from eventType and payload.
// Channel and Target must be nil — the consumer resolves them on its own.
func TestToPublishOutboxEventRequest(t *testing.T) {
	// ARRANGE
	eventType := runtimeenums.OutboxEventExampleItemCreated
	payload := json.RawMessage(`{"account_id":"123"}`)

	// ACT
	result := ToPublishOutboxEventRequest(eventType, payload)

	// ASSERT
	require.NotNil(t, result)
	assert.Equal(t, string(eventType), result.EventType)
	assert.Nil(t, result.Channel)
	assert.Nil(t, result.Target)
	assert.JSONEq(t, `{"account_id":"123"}`, string(result.Payload))
}

// TestToPublishOutboxEventRequest_NilPayload verifies that a nil payload is passed through correctly.
func TestToPublishOutboxEventRequest_NilPayload(t *testing.T) {
	// ACT
	result := ToPublishOutboxEventRequest(runtimeenums.OutboxEventExampleItemCreated, nil)

	// ASSERT
	require.NotNil(t, result)
	assert.Equal(t, string(runtimeenums.OutboxEventExampleItemCreated), result.EventType)
	assert.Nil(t, result.Payload)
}

// TestToOutboxInsertRequest verifies the conversion of the outbound request into a service InsertRequest.
// All fields must be copied 1-to-1.
func TestToOutboxInsertRequest(t *testing.T) {
	// ARRANGE
	channel := "telegram"
	target := "user:42"
	req := &runtimedto.PublishOutboxEventRequest{
		EventType: "example.item.created",
		Channel:   &channel,
		Target:    &target,
		Payload:   json.RawMessage(`{"key":"value"}`),
	}

	// ACT
	result := ToOutboxInsertRequest(req)

	// ASSERT
	require.NotNil(t, result)
	assert.Equal(t, req.EventType, result.EventType)
	require.NotNil(t, result.Channel)
	assert.Equal(t, "telegram", *result.Channel)
	require.NotNil(t, result.Target)
	assert.Equal(t, "user:42", *result.Target)
	assert.JSONEq(t, `{"key":"value"}`, string(result.Payload))
}

// TestToOutboxInsertRequest_NilChannelAndTarget verifies that nil values
// for Channel and Target are passed through correctly.
func TestToOutboxInsertRequest_NilChannelAndTarget(t *testing.T) {
	// ARRANGE
	req := &runtimedto.PublishOutboxEventRequest{
		EventType: "some.event",
		Channel:   nil,
		Target:    nil,
		Payload:   json.RawMessage(`{}`),
	}

	// ACT
	result := ToOutboxInsertRequest(req)

	// ASSERT
	require.NotNil(t, result)
	assert.Nil(t, result.Channel)
	assert.Nil(t, result.Target)
}
