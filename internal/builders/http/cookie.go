package http

import (
	config "template-service/internal/bootstrap/data"
	technical "template-service/internal/constants/technical/integrations/enums"
	"net/http"
	"time"
)

func BuildRefreshTokenCookie(authCfg config.AuthConfig, token string) *http.Cookie {
	maxAge := int(authCfg.RefreshTTL.Seconds())
	if maxAge < 0 {
		maxAge = 0
	}

	return &http.Cookie{
		Name:     authCfg.Cookie.Name,
		Value:    token,
		Path:     authCfg.Cookie.Path,
		Domain:   authCfg.Cookie.Domain,
		MaxAge:   maxAge,
		HttpOnly: authCfg.Cookie.HTTPOnly,
		Secure:   authCfg.Cookie.Secure,
		SameSite: technical.ResolveAuthCookieSameSite(authCfg.Cookie.SameSite),
		Expires:  time.Now().Add(authCfg.RefreshTTL),
	}
}

func BuildClearRefreshTokenCookie(authCfg config.AuthConfig) *http.Cookie {
	return &http.Cookie{
		Name:     authCfg.Cookie.Name,
		Value:    "",
		Path:     authCfg.Cookie.Path,
		Domain:   authCfg.Cookie.Domain,
		MaxAge:   -1,
		HttpOnly: authCfg.Cookie.HTTPOnly,
		Secure:   authCfg.Cookie.Secure,
		SameSite: technical.ResolveAuthCookieSameSite(authCfg.Cookie.SameSite),
		Expires:  time.Unix(0, 0),
	}
}
