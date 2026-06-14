package validate

import (
	"strings"
)

var allowedMime map[string]struct{}

func InitAllowedExtensions(values []string) {
	allowedMime = make(map[string]struct{})

	for _, m := range values {
		m = strings.TrimSpace(strings.ToLower(m))
		if m == "" {
			continue
		}
		allowedMime[m] = struct{}{}
	}
}

func IsAllowed(mimeType string) bool {
	if allowedMime == nil {
		return false
	}

	mimeType = strings.TrimSpace(strings.ToLower(mimeType))
	if mimeType == "" {
		return false
	}

	_, ok := allowedMime[mimeType]
	return ok
}
