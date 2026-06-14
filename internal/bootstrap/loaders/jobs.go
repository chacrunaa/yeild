package loaders

import (
	"template-service/internal/constants/technical/config"
	msg "template-service/internal/constants/technical/system/message"
	"fmt"
	"os"

	"github.com/google/uuid"
)

// AppendRuntimeJobEnv adds the runtime.job id to the env of the child job process.
func AppendRuntimeJobEnv(env []string, jobID *uuid.UUID) []string {
	if jobID == nil {
		return env
	}

	return append(env, config.RuntimeJobIDEnvKey+config.EnvAssignDelimiter+jobID.String())
}

// ResolveRuntimeJobIDFromEnv reads the runtime.job id from the process environment.
func ResolveRuntimeJobIDFromEnv() (*uuid.UUID, error) {
	raw := os.Getenv(config.RuntimeJobIDEnvKey)
	if raw == "" {
		return nil, nil
	}

	jobID, err := uuid.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf(msg.ConfigRuntimeJobInvalidUUIDFmt, config.RuntimeJobIDEnvKey, err)
	}

	return &jobID, nil
}
