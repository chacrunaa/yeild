package loaders

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// AppendRuntimeJobEnv
// ---------------------------------------------------------------------------

func TestAppendRuntimeJobEnv_NilJobID_ReturnsOriginal(t *testing.T) {
	base := []string{"FOO=bar"}

	result := AppendRuntimeJobEnv(base, nil)

	assert.Equal(t, base, result)
}

func TestAppendRuntimeJobEnv_AppendsEnvVar(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	base := []string{"FOO=bar"}

	result := AppendRuntimeJobEnv(base, &id)

	require.Len(t, result, 2)
	assert.Equal(t, "TEMPLATE_RUNTIME_JOB_ID=11111111-1111-1111-1111-111111111111", result[1])
}

func TestAppendRuntimeJobEnv_DoesNotMutateOriginal(t *testing.T) {
	id := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	base := make([]string, 0, 4)
	base = append(base, "A=1")

	_ = AppendRuntimeJobEnv(base, &id)

	assert.Len(t, base, 1)
}

// ---------------------------------------------------------------------------
// ResolveRuntimeJobIDFromEnv
// ---------------------------------------------------------------------------

func TestResolveRuntimeJobIDFromEnv_EmptyEnv_ReturnsNil(t *testing.T) {
	t.Setenv("TEMPLATE_RUNTIME_JOB_ID", "")

	result, err := ResolveRuntimeJobIDFromEnv()

	require.NoError(t, err)
	assert.Nil(t, result)
}

func TestResolveRuntimeJobIDFromEnv_ValidUUID(t *testing.T) {
	expected := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	t.Setenv("TEMPLATE_RUNTIME_JOB_ID", expected.String())

	result, err := ResolveRuntimeJobIDFromEnv()

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, expected, *result)
}

func TestResolveRuntimeJobIDFromEnv_InvalidUUID_ReturnsError(t *testing.T) {
	t.Setenv("TEMPLATE_RUNTIME_JOB_ID", "not-a-uuid")

	result, err := ResolveRuntimeJobIDFromEnv()

	assert.Error(t, err)
	assert.Nil(t, result)
}
