package launcher

import (
	"github.com/google/uuid"
)

// Launcher starts the subprocess of a specific background job.
type Launcher interface {
	Start(jobType string, targetDate *string, jobID *uuid.UUID) error
}
