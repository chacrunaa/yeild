package utils

import (
	"encoding/json"
	"fmt"
)

// MarshalJSON serializes an arbitrary payload into JSON.
func MarshalJSON[T any](payload T) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("json serialization error: %w", err)
	}
	return raw, nil
}

// MarshalRawJSON serializes a payload into a json.RawMessage.
func MarshalRawJSON[T any](payload T) (json.RawMessage, error) {
	raw, err := MarshalJSON(payload)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

// UnmarshalJSON deserializes a JSON payload into the target struct.
func UnmarshalJSON[T any](payload []byte, dst *T) error {
	if err := json.Unmarshal(payload, dst); err != nil {
		return fmt.Errorf("json deserialization error: %w", err)
	}
	return nil
}

// DecodeJSON deserializes a JSON payload and returns a new instance of T.
func DecodeJSON[T any](payload []byte) (*T, error) {
	var dst T
	if err := UnmarshalJSON(payload, &dst); err != nil {
		return nil, err
	}
	return &dst, nil
}
