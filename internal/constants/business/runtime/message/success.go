package message

// Jobs — lifecycle
const (
	JobCompleted                    = "Job completed successfully"
	JobShutdownFinished             = "Graceful job shutdown completed"
	OutboundContainerInitSuccessLog = "Outbound container initialized successfully"

	JobListSuccessLog  = "Background job run list retrieved"
	JobGetSuccessLog   = "Background job run retrieved"
	JobRerunSuccessLog = "Background job queued for rerun"
)
