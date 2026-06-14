package utils

import (
	"errors"
	"strings"
)

// SafeString dereferences a string pointer, returning an empty string for nil.
func SafeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// NonEmptyStringPtr returns nil for a nil or empty string.
func NonEmptyStringPtr(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

// ParseRequiredTrimmedString returns a required non-empty string after trimming.
func ParseRequiredTrimmedString(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("required string is empty after trim")
	}

	return trimmed, nil
}
