package logger

import (
	"context"
	com "template-service/internal/constants/technical"

	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"

	"go.uber.org/zap"
)

// WithContext adds correlation fields from ctx to the logger
func (l *Logger) WithContext(ctx context.Context) *Logger {
	if l == nil || ctx == nil {
		return l
	}

	fields := make([]zap.Field, 0, 2)

	if id, ok := contexthttp.GetRequestID(ctx); ok {
		fields = append(fields, zap.String(com.RequestID, id))
	}
	if uid, ok := contexthttp.GetUserID(ctx); ok {
		fields = append(fields, zap.String(com.UserId, uid.String()))
	}

	if len(fields) == 0 {
		return l
	}
	return &Logger{Logger: l.Logger.With(fields...)}
}
