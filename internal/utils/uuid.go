package utils

import (
	"github.com/google/uuid"
)

// ParseUUID converts a transport string into a UUID.
func ParseUUID(raw string) (uuid.UUID, error) {
	return uuid.Parse(raw)
}

func ParseUUIDPtr(v string) *uuid.UUID {
	if v == "" {
		return nil
	}

	id, err := uuid.Parse(v)
	if err != nil {
		return nil
	}

	return &id
}

// FromStrings converts a slice of strings into a slice of uuid.UUID.
// Returns the first parsing error encountered without wrapping.
// Used for bulk loading of UUIDs from input data.
func FromStrings(stringList []string) ([]uuid.UUID, error) {
	uuidList := make([]uuid.UUID, 0, len(stringList))

	for _, value := range stringList {
		parsedUUID, parseErr := uuid.Parse(value)
		if parseErr != nil {
			return nil, parseErr
		}
		uuidList = append(uuidList, parsedUUID)
	}

	return uuidList, nil
}

// ContainsUUID checks whether a UUID is present in the list.
func ContainsUUID(haystack []uuid.UUID, needle uuid.UUID) bool {
	for _, v := range haystack {
		if v == needle {
			return true
		}
	}
	return false
}

// DeduplicateUUIDs removes duplicate UUIDs while preserving the order of first occurrence.
func DeduplicateUUIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	result := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

// ToStrings converts a slice of uuid.UUID into a slice of strings.
// Used for serializing UUIDs to JSON or passing them outward.
func ToStrings(uuidList []uuid.UUID) []string {
	stringList := make([]string, 0, len(uuidList))

	for _, id := range uuidList {
		stringList = append(stringList, id.String())
	}

	return stringList
}
