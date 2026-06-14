package message

// Runtime / Jobs
const (
	JobLoadFailedMsg          = "Failed to retrieve background job run list"
	JobNotFoundMsg            = "Background job run not found"
	JobUnknownTypeMsg         = "Unknown background job type"
	JobAlreadyRunningMsg      = "Background job is already running"
	JobRerunFailedMsg         = "Failed to rerun background job"
	JobInvalidUUIDMsg         = "Invalid background job identifier"
	JobLogListFailed          = "Error retrieving background job run list"
	JobLogGetFailed           = "Error retrieving background job run"
	JobLogLockCheckFailed     = "Error checking background job lock"
	JobLogLockListFailed      = "Error retrieving active background job locks"
	JobLogCreateFailed        = "Error creating background job run record"
	JobLogRerunStartFailed    = "Error starting background job subprocess"
	JobLogMetricsUpdateFailed = "Error updating background job run metrics"

	JobLogPermissionCheckFailed = "Error checking permissions for background job operation"
	JobLogPermissionDenied      = "Insufficient permissions for background job operation"
	JobLogPaginationInvalid     = "Invalid pagination parameters for background job request"
	JobNotFoundLog              = "Background job run not found"
	JobUnknownTypeLog           = "Unknown background job type"
	JobInvalidDateLog           = "Invalid background job rerun date"
	JobAlreadyRunningLog        = "Background job is already running"
)

// Jobs
const (
	JobInitFailed       = "Failed to initialize job"
	JobFailed           = "Job finished with an error"
	JobShutdownFailed   = "Error during job shutdown"
	JobPanicRecoveredFm = "panic recovered: %v"
)

// Jobs — template dispatch (reference job)
const (
	TemplateCycleCompletedLog      = "template: runtime.outbox delivery cycle completed"
	TemplatePanicLog               = "template: panic while processing runtime.outbox record"
	TemplateMetricsUpdateFailedLog = "template: error updating runtime.job metrics"
)

// Outbox service — runtime.outbox operations in the service layer.
const (
	OutboxInsertFailedLog              = "runtime.outbox: error inserting record"
	OutboxListPendingFailedLog         = "runtime.outbox: error selecting pending records"
	OutboxMarkSentFailedLog            = "runtime.outbox: error marking record as sent"
	OutboxMarkFailedFailedLog          = "runtime.outbox: error incrementing record attempt"
	OutboxDeleteOlderThanFailedLog     = "runtime.outbox: error deleting records older than TTL"
	OutboxDeliveryFailureRegisteredLog = "runtime.outbox: record marked as failed-attempt"
)
