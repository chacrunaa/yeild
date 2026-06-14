package launcher

import (
	"template-service/internal/constants/business/runtime/enums/domain/jobs"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildGoRunArgs_SpendIngestionIncludesDate(t *testing.T) {
	targetDate := "2026-04-12"

	args, ok := buildGoRunArgs(string(jobs.JobNameTemplate), &targetDate)

	require.True(t, ok)
	assert.Equal(t, []string{"run", "./cmd/jobs/template", "--date", "2026-04-12"}, args)
}

func TestBuildGoRunArgs_UnknownJobType(t *testing.T) {
	args, ok := buildGoRunArgs("unknown-job", nil)

	require.False(t, ok)
	assert.Nil(t, args)
}

func TestCommandLauncher_StartUnknownJobType(t *testing.T) {
	err := NewCommandLauncher().Start("unknown-job", nil, nil)

	require.Error(t, err)
	assert.ErrorIs(t, err, exec.ErrNotFound)
}
