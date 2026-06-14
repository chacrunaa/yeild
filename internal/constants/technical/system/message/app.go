package message

const (
	HTTPAccessLog                   = "HTTP access"
	OutboundContainerInitStartedLog = "Outbound container initialization started"
	HTTPMiddlewareInitStartedLog    = "HTTP middleware initialization started"
	HTTPMiddlewareInitCompletedLog  = "HTTP middleware initialization completed successfully"
)

// App lifecycle — graceful application shutdown.
const (
	AppShutdownStartedLog   = "Graceful application shutdown started"
	AppShutdownCompletedLog = "Graceful application shutdown completed successfully"
	AppGormDBCloseLog       = "Closing GORM *sql.DB connection"
	AppGormDBCloseFailedLog = "Failed to close GORM *sql.DB"
	AppDatabaseCloseLog     = "Closing database connection"
)

// Config loading
const (
	ConfigLoadStarted      = "Application configuration loading started"
	ConfigEnvDetectedFmt   = "Current environment: %s"
	ConfigEnvFoundFmt      = "Variable %s found: %s"
	ConfigEnvDefaultedFmt  = "Variable %s is not set, using default environment: %s"
	ConfigDotEnvSkippedFmt = "Mode %s: file %s is not used"
	ConfigDotEnvLoadedFmt  = "File %s loaded successfully"
	ConfigDotEnvMissingFmt = "File %s not found, using environment variables"
	ConfigEnvLoading       = "Loading environment variables"
	ConfigEnvLoaded        = "Environment variables loaded successfully"
	ConfigParsing          = "Parsing configuration"
	ConfigParsed           = "Configuration parsed successfully"
	ConfigLoaded           = "Configuration loaded successfully"
	ConfigMustLoadFailed   = "Failed to load configuration"
)
