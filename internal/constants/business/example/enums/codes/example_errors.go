package codes

import (
	"net/http"

	titles "template-service/internal/constants/business/example"
	"template-service/internal/constants/business/example/message"
	enumdomains "template-service/internal/constants/technical"
)

// example — domain errors of the reference domain.
//
// Codes use the dedicated prefix 0190xxxx so they don't overlap with production
// domains. Each error is built via enumdomains.NewErrorInfo(code, http,
// title, message, retryable, severity) — the single error contract of the application.
var (
	ItemInvalidUUID = enumdomains.NewErrorInfo(
		"01900000",
		http.StatusBadRequest,
		titles.ItemNotFoundTitle,
		message.ItemNotFoundMsg,
		false,
		enumdomains.SeverityWarning,
	)
	ItemNotFound = enumdomains.NewErrorInfo(
		"01900001",
		http.StatusNotFound,
		titles.ItemNotFoundTitle,
		message.ItemNotFoundMsg,
		false,
		enumdomains.SeverityWarning,
	)
	ItemStatusInvalid = enumdomains.NewErrorInfo(
		"01900002",
		http.StatusBadRequest,
		titles.ItemStatusInvalidTitle,
		message.ItemStatusInvalidMsg,
		false,
		enumdomains.SeverityWarning,
	)
	ItemCreateFailed = enumdomains.NewErrorInfo(
		"01900010",
		http.StatusInternalServerError,
		titles.ItemCreateFailedTitle,
		message.ItemCreateFailedMsg,
		true,
		enumdomains.SeverityError,
	)
	ItemLoadFailed = enumdomains.NewErrorInfo(
		"01900011",
		http.StatusInternalServerError,
		titles.ItemLoadFailedTitle,
		message.ItemLoadFailedMsg,
		true,
		enumdomains.SeverityError,
	)
	ItemListFailed = enumdomains.NewErrorInfo(
		"01900012",
		http.StatusInternalServerError,
		titles.ItemListFailedTitle,
		message.ItemListFailedMsg,
		true,
		enumdomains.SeverityError,
	)
)
