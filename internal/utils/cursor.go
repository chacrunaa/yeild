package utils

import (
	config "template-service/internal/bootstrap/data"
	"encoding/base64"
	"fmt"
)

// EncodeCursor serializes a payload into an opaque base64 string for cursor-based pagination.
func EncodeCursor[T any](payload T) (string, error) {
	raw, err := MarshalJSON(payload)
	if err != nil {
		return "", fmt.Errorf("cursor serialization error: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// DecodeCursorPtr decodes an optional cursor string into a struct T.
// Returns nil if the string is absent or on a decoding error.
func DecodeCursorPtr[T any](cursor *string) *T {
	if cursor == nil || *cursor == "" {
		return nil
	}
	var dst T
	if err := DecodeCursor(*cursor, &dst); err != nil {
		return nil
	}
	return &dst
}

// DecodeCursor parses an opaque cursor string back into a payload.
func DecodeCursor[T any](cursor string, dst *T) error {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return fmt.Errorf("failed to decode cursor from base64: %w", err)
	}
	if err := UnmarshalJSON(raw, dst); err != nil {
		return fmt.Errorf("failed to deserialize cursor from json: %w", err)
	}
	return nil
}

// DecodeOptionalCursor decodes a cursor if provided; an empty cursor is treated as the first page.
func DecodeOptionalCursor[T any](cursor string) (*T, error) {
	if cursor == "" {
		return nil, nil
	}
	var dst T
	if err := DecodeCursor(cursor, &dst); err != nil {
		return nil, err
	}
	return &dst, nil
}

// NormalizeCursorLimit normalizes the limit for cursor-based pagination based on the shared pagination config.
func NormalizeCursorLimit(cfg config.PaginationConfig, requested int) int {
	return ClampLimit(requested, cfg.DefaultPageSize, cfg.MaxPageSize)
}

// TrimCursorPage trims the auxiliary limit+1 record and returns whether a next page exists.
func TrimCursorPage[T any](rows []T, limit int) ([]T, bool) {
	if len(rows) > limit {
		return rows[:limit], true
	}
	return rows, false
}

// BuildNextCursorFromLast builds next_cursor from the last record of the page.
// On an encoding error it returns nil so as not to break data output.
func BuildNextCursorFromLast[T any, C any](
	pageRows []T,
	hasMore bool,
	cursorFromRow func(T) C,
	encode func(C) (string, error),
) *string {
	if !hasMore || len(pageRows) == 0 {
		return nil
	}

	encoded, err := encode(cursorFromRow(pageRows[len(pageRows)-1]))
	if err != nil {
		return nil
	}
	return &encoded
}
