package enums

import (
	"net/http"
	"strings"
)

const (
	AuthCookieSameSiteDefault = "default"
	AuthCookieSameSiteStrict  = "strict"
	AuthCookieSameSiteLax     = "lax"
	AuthCookieSameSiteNone    = "none"
)

func ResolveAuthCookieSameSite(raw string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case AuthCookieSameSiteDefault:
		return http.SameSiteDefaultMode
	case AuthCookieSameSiteStrict:
		return http.SameSiteStrictMode
	case AuthCookieSameSiteLax:
		return http.SameSiteLaxMode
	case AuthCookieSameSiteNone:
		return http.SameSiteNoneMode
	default:
		return http.SameSiteDefaultMode
	}
}
