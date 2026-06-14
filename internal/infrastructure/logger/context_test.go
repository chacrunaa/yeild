package logger_test

import (
	"context"
	com "template-service/internal/constants/technical"
	"testing"

	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/infrastructure/logger/loggertest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWithContext_EmptyCtx_ReturnsSameLogger — for an empty ctx, WithContext adds no fields.
func TestWithContext_EmptyCtx_ReturnsSameLogger(t *testing.T) {
	base, core := loggertest.NewLogger()

	base.WithContext(context.Background()).Info("test message")

	entries := core.Snapshot()
	require.Len(t, entries, 1)
	assert.Empty(t, entries[0].Fields, "an empty ctx should not add any fields")
}

// TestWithContext_AddsRequestID — request_id from ctx ends up in the zap fields.
func TestWithContext_AddsRequestID(t *testing.T) {
	base, core := loggertest.NewLogger()

	ctx := contexthttp.SetRequestID(context.Background(), "req-abc")
	base.WithContext(ctx).Info("test")

	entries := core.Snapshot()
	require.Len(t, entries, 1)
	assert.Equal(t, "req-abc", entries[0].Fields[com.RequestID])
	_, hasUserID := entries[0].Fields[com.UserId]
	assert.False(t, hasUserID, "user_id should not appear if it is not in ctx")
}

// TestWithContext_AddsUserID — user_id from UserContext ends up in the zap fields.
func TestWithContext_AddsUserID(t *testing.T) {
	base, core := loggertest.NewLogger()

	uid := uuid.New()
	uc := contexthttp.NewUserContext(uid, contexthttp.RoleType(""), nil, nil)
	ctx := contexthttp.SetUserContext(context.Background(), uc)

	base.WithContext(ctx).Info("test")

	entries := core.Snapshot()
	require.Len(t, entries, 1)
	assert.Equal(t, uid.String(), entries[0].Fields[com.UserId])
}

// TestWithContext_NilLoggerSafe — a nil logger does not panic and returns nil.
func TestWithContext_NilLoggerSafe(t *testing.T) {
	var l *logger.Logger
	got := l.WithContext(context.Background())
	assert.Nil(t, got)
}

// TestWithContext_NilContextSafe — a nil ctx does not panic and returns the original logger.
func TestWithContext_NilContextSafe(t *testing.T) {
	base, _ := loggertest.NewLogger()
	//nolint:staticcheck // SA1012: we are specifically testing nil resilience
	got := base.WithContext(nil)
	assert.Same(t, base, got)
}
