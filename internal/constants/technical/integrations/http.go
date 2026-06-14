package integrations

// HTTP request/response headers used in the handler and outbound transport layers.
const (
	HeaderAuthorization  = "Authorization"
	HeaderContentType    = "Content-Type"
	HeaderAccept         = "Accept"
	HeaderXAPIKey        = "X-Api-Key"
	HeaderXRequestID     = "X-Request-ID"
	HeaderIdempotencyKey = "Idempotency-Key"

	BearerPrefix    = "Bearer "
	ApplicationJSON = "application/json"
)

// Span names for transport clients.
const (
	SpanNamePrefixNotification = "notification "
	SpanNameHTTPServer         = "http-server"
)

// Request value sources for transport-layer logging and diagnostics.
const (
	RequestValueSourcePath   = "path"
	RequestValueSourceHeader = "header"
	RequestValueSourceCookie = "cookie"
)

// URL path parameters of the chi router.
const (
	URLParamItemID = "itemId"
)
