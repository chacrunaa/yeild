package codes

import (
	titles "template-service/internal/constants/business/runtime"
	"template-service/internal/constants/business/runtime/message"
	enumdomains "template-service/internal/constants/technical"
	"net/http"
)

// runtime/jobs — background jobs.
var (
	JobInvalidUUID = enumdomains.NewErrorInfo(
		"01060000",
		http.StatusBadRequest,
		titles.JobInvalidUUIDTitle,
		message.JobInvalidUUIDMsg,
		false,
		enumdomains.SeverityWarning,
	)
	JobNotFound = enumdomains.NewErrorInfo(
		"01060001",
		http.StatusNotFound,
		titles.JobNotFoundTitle,
		message.JobNotFoundMsg,
		false,
		enumdomains.SeverityWarning,
	)
	JobUnknownType = enumdomains.NewErrorInfo(
		"01060002",
		http.StatusUnprocessableEntity,
		titles.JobUnknownTypeTitle,
		message.JobUnknownTypeMsg,
		false,
		enumdomains.SeverityWarning,
	)
	JobLoadFailed = enumdomains.NewErrorInfo(
		"01060010",
		http.StatusInternalServerError,
		titles.JobLoadFailedTitle,
		message.JobLoadFailedMsg,
		true,
		enumdomains.SeverityError,
	)
	JobRerunFailed = enumdomains.NewErrorInfo(
		"01060030",
		http.StatusInternalServerError,
		titles.JobRerunFailedTitle,
		message.JobRerunFailedMsg,
		true,
		enumdomains.SeverityError,
	)
	JobAlreadyRunning = enumdomains.NewErrorInfo(
		"01060050",
		http.StatusConflict,
		titles.JobAlreadyRunningTitle,
		message.JobAlreadyRunningMsg,
		false,
		enumdomains.SeverityWarning,
	)
)
