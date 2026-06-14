package message

// Jobs
const (
	JobStarted         = "Job started"
	JobShutdownStarted = "Graceful job shutdown started"
	JobDBCloseLog      = "Closing job database connection"

	JobListStartedLog  = "Started retrieving background job run list"
	JobGetStartedLog   = "Started retrieving background job run"
	JobRerunStartedLog = "Started rerunning background job"
)
