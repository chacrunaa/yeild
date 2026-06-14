package job

import (
	"strings"
	"time"
)

// parseTargetDate normalizes the target date in YYYY-MM-DD format.
func parseTargetDate(value *string) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
