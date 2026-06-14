package codes

import (
	enumdomains "template-service/internal/constants/technical"
	titles "template-service/internal/constants/technical/system"
	"template-service/internal/constants/technical/system/message"
	"net/http"
)

// system base — internal runtime errors.
var (
	SystemUnknown = enumdomains.NewErrorInfo(
		"01000000",
		http.StatusInternalServerError,
		titles.SystemUnknownTitle,
		message.SystemUnknownMsg,
		true,
		enumdomains.SeverityCritical,
	)
	OutboundClientNotBound = enumdomains.NewErrorInfo(
		"01000001",
		http.StatusInternalServerError,
		titles.OutboundClientNotBoundTitle,
		message.OutboundClientNotBoundMsg,
		false,
		enumdomains.SeverityCritical,
	)
)

// validation — JSON, basic field validation, date, cursor, idempotency-key.
var (
	InvalidJSONBody = enumdomains.NewErrorInfo(
		"01000100",
		http.StatusBadRequest,
		titles.InvalidJSONBodyTitle,
		message.MsgInvalidJSONBody,
		false,
		enumdomains.SeverityWarning,
	)
	ValidationFailed = enumdomains.NewErrorInfo(
		"01000101",
		http.StatusBadRequest,
		titles.ValidationFailedTitle,
		message.MsgValidationFailed,
		false,
		enumdomains.SeverityWarning,
	)
	ValidationDate = enumdomains.NewErrorInfo(
		"01000102",
		http.StatusBadRequest,
		titles.ValidationDateTitle,
		message.ValidationInvalidDate,
		false,
		enumdomains.SeverityWarning,
	)
	ValidationCursor = enumdomains.NewErrorInfo(
		"01000103",
		http.StatusBadRequest,
		titles.ValidationCursorTitle,
		message.ValidationInvalidCursor,
		false,
		enumdomains.SeverityWarning,
	)
	ValidationInvalidIdempotencyKey = enumdomains.NewErrorInfo(
		"01000104",
		http.StatusBadRequest,
		titles.ValidationInvalidIdempotencyKeyTitle,
		message.ValidationInvalidIdempotencyKeyMsg,
		false,
		enumdomains.SeverityWarning,
	)
)
