package utils

import (
	"net/url"
	"path"
	"strings"
)

// NormalizeBaseURL removes the trailing slash from a base URL.
func NormalizeBaseURL(baseURL string) string {
	return strings.TrimRight(baseURL, "/")
}

// NormalizeAPIVersion removes leading and trailing slashes from the API version.
func NormalizeAPIVersion(apiVersion string) string {
	return strings.Trim(apiVersion, "/")
}

// ResolvePreferredToken returns the primary token if it is set, otherwise the fallback.
func ResolvePreferredToken(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}

	return fallback
}

// BuildURL assembles an absolute URL from base, endpoint, and query string.
func BuildURL(base, endpoint string, query url.Values) (string, error) {
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	baseURL.Path = path.Join(baseURL.Path, endpoint)
	baseURL.RawQuery = query.Encode()

	return baseURL.String(), nil
}
