package technical

// ErrorSeverity describes the severity of an error for the client and monitoring systems.
type ErrorSeverity string

const (
	// SeverityInfo — informational state, requires no action.
	SeverityInfo ErrorSeverity = "info"
	// SeverityWarning — the user made a mistake, system behavior is correct.
	SeverityWarning ErrorSeverity = "warning"
	// SeverityError — the operation failed, intervention is required.
	SeverityError ErrorSeverity = "error"
	// SeverityCritical — system invariant violation, an incident.
	SeverityCritical ErrorSeverity = "critical"
)

// ErrorInfo — registry entry for a business code.
type ErrorInfo struct {
	code       string
	httpStatus int
	title      string
	message    string
	retryable  bool
	severity   ErrorSeverity
}

// NewErrorInfo creates a registry entry for a business code.
func NewErrorInfo(code string, httpStatus int, title, message string, retryable bool, severity ErrorSeverity) ErrorInfo {
	return ErrorInfo{
		code:       code,
		httpStatus: httpStatus,
		title:      title,
		message:    message,
		retryable:  retryable,
		severity:   severity,
	}
}

// Code returns the 8-character business code "SSDDPPNN".
func (e ErrorInfo) Code() string { return e.code }

// HTTPStatus returns the HTTP status fixed in the registry for this code.
func (e ErrorInfo) HTTPStatus() int { return e.httpStatus }

// Title — short error title in Russian (3-6 words).
func (e ErrorInfo) Title() string { return e.title }

// Message — full user-facing message in Russian.
func (e ErrorInfo) Message() string { return e.message }

// Retryable indicates whether the client may retry the request unchanged.
func (e ErrorInfo) Retryable() bool { return e.retryable }

// Severity returns the severity level of the error.
func (e ErrorInfo) Severity() ErrorSeverity { return e.severity }

// Error implements the error interface.
func (e ErrorInfo) Error() string { return e.message }
