package launcher

import (
	"context"
	jobs2 "template-service/internal/constants/business/runtime/enums/domain/jobs"
	"os"
	"os/exec"

	"template-service/internal/bootstrap/loaders"

	"github.com/google/uuid"
)

// CommandLauncher runs a runtime job as a subprocess.
type CommandLauncher struct{}

// NewCommandLauncher creates a launcher for the subprocess implementation.
func NewCommandLauncher() *CommandLauncher {
	return &CommandLauncher{}
}

// Start spawns a separate process for a specific background job.
func (l *CommandLauncher) Start(jobType string, targetDate *string, jobID *uuid.UUID) error {
	args, ok := buildGoRunArgs(jobType, targetDate)
	if !ok {
		return exec.ErrNotFound
	}

	cmd := exec.CommandContext(context.Background(), "go", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = loaders.AppendRuntimeJobEnv(os.Environ(), jobID)

	if err := cmd.Start(); err != nil {
		return err
	}

	go func() {
		_ = cmd.Wait()
	}()

	return nil
}

func buildGoRunArgs(jobType string, targetDate *string) ([]string, bool) {
	commandPath, ok := jobs2.RuntimeJobType(jobType).CommandPath()
	if !ok {
		return nil, false
	}

	args := []string{"run", commandPath}
	if targetDate != nil && jobType == string(jobs2.JobNameTemplate) {
		args = append(args, "--date", *targetDate)
	}

	return args, true
}
