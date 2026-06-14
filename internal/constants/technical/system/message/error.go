package message

// Database
const (
	DatabaseParseConfigFailedLog = "Failed to parse PostgreSQL connection string"
	DatabaseParseConfigFailedFmt = "database: parse config: %w"
)

// System
const (
	SystemUnknownMsg          = "Unknown system error"
	OutboundClientNotBoundMsg = "Outbound client is not bound to the domain container"
)

// Validation
const (
	LogInvalidJSONBody              = "Invalid JSON request body"
	LogInvalidQueryParams           = "Invalid request query parameters"
	LogValidationError              = "Request structure validation error"
	LogValidationFieldFailed        = "Field validation error"
	LogPathParamValidationFailed    = "HTTP request path parameter validation error"
	LogRequestValueMissing          = "Required HTTP request transport value is missing"
	LogRequestValueValidationFailed = "HTTP request transport value validation error"
	LogPreparedPathValueMissing     = "Prepared path value is missing from the HTTP request context"
	MsgInvalidJSONBody              = "Invalid JSON request body"
	MsgValidationFailed             = "Request data validation error"
	ValidationFieldRequired         = "Field is required"
	ValidationMinLength             = "Minimum field length"
	ValidationMaxLength             = "Maximum field length"
	ValidationInvalidUUID           = "Invalid UUID format"
	ValidationInvalidDate           = "Invalid date format"
	ValidationInvalidCursor         = "Invalid pagination cursor format"
	ValidationInvalidValue          = "Invalid field value"
	FormDecoderIntSliceConvertError = "Failed to convert string to int"

	ValidationInvalidIdempotencyKeyMsg = "Invalid Idempotency-Key header"
	ValidationQueryDecodeFailedFmt     = "Failed to decode query parameters: %s"
)

// Config loading
const (
	ConfigEnvLoadErrFmt               = "Failed to load environment variables: %v"
	ConfigParseErrFmt                 = "Failed to parse configuration: %v"
	ConfigValidateErrFmt              = "Configuration validation error: %v"
	ConfigLoadFromEnvFailedFmt        = "failed to load environment variables: %w"
	ConfigUnmarshalFailedFmt          = "failed to parse configuration: %w"
	ConfigValidationMustBePositiveFmt = "%s must be > 0"
	ConfigValidationMustBeGreaterFmt  = "%s must be > %s"
	ConfigValidationMustBeLTEFmt      = "%s must be <= %s"
	ConfigValidationMustBeSetWhenFmt  = "%s must be set when %s is configured"
	ConfigRuntimeJobInvalidUUIDFmt    = "%s contains invalid uuid: %w"
)

// Config / Constants
const (
	ConfigValueMissingMsg       = "Value is missing in the configuration"
	ConstInvalidRoleType        = "Invalid user role"
	ConstInvalidSupportCellType = "Invalid support cell type"
)

// Pagination
const (
	PaginationInvalidPageLog     = "page must be >= %d"
	PaginationInvalidPageSizeLog = "pageSize must be between %d and %d"
)
