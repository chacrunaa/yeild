package enums

// OutboundHTTPErrorCode is the technical code for a generic outbound HTTP call error.
type OutboundHTTPErrorCode string

const (
	OutboundHTTPErrorCodeDecodeResponse       OutboundHTTPErrorCode = "decode_response"
	OutboundHTTPErrorCodeRequestCanceled      OutboundHTTPErrorCode = "request_canceled"
	OutboundHTTPErrorCodeUnexpectedRequest    OutboundHTTPErrorCode = "unexpected_http_request"
	OutboundHTTPErrorCodeTimeout              OutboundHTTPErrorCode = "timeout"
	OutboundHTTPErrorCodeServerError          OutboundHTTPErrorCode = "server_error"
	OutboundHTTPErrorCodeRateLimited          OutboundHTTPErrorCode = "rate_limited"
	OutboundHTTPErrorCodeUnexpectedHTTPStatus OutboundHTTPErrorCode = "unexpected_http_status"
)
