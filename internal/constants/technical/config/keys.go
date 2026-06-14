package config

// koanf/mapstructure configuration keys.
const (
	ConfigKeyServerPort                                       = "server.port"
	ConfigKeyAuthAccessTTL                                    = "auth.accessttl"
	ConfigKeyAuthRefreshTTL                                   = "auth.refreshttl"
	ConfigKeyAuthCookieName                                   = "auth.cookie.name"
	ConfigKeyAuthCookiePath                                   = "auth.cookie.path"
	ConfigKeyAuthCookieHTTPOnly                               = "auth.cookie.httponly"
	ConfigKeyAuthCookieSameSite                               = "auth.cookie.samesite"
	ConfigKeyPaginationEmptyPage                              = "pagination.emptypage"
	ConfigKeyPaginationDefaultPage                            = "pagination.defaultpage"
	ConfigKeyPaginationDefaultPageSize                        = "pagination.defaultpagesize"
	ConfigKeyPaginationMaxPageSize                            = "pagination.maxpagesize"
)
