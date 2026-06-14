package config

// DotEnvFileName — name of the dotenv file used for local configuration loading.
const DotEnvFileName = ".env"

// Common configuration symbols and delimiters.
const (
	ConfigKeyDelimiter = "."
	EnvNameDelimiter   = "_"
	EnvAssignDelimiter = "="
)

// Default authentication cookie values.
const (
	DefaultAuthCookieName     = "refresh_token"
	DefaultAuthCookiePath     = "/"
	DefaultAuthCookieSameSite = "Lax"
)

// DefaultServerPort — HTTP server port used when APP_SERVER_PORT is not set.
const DefaultServerPort = "8080"
