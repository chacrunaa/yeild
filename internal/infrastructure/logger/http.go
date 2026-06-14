package logger

import (
	msg "template-service/internal/constants/technical"
	"net/http"

	"go.uber.org/zap"
)

// HTTPError — an HTTP error (status >= 400)
func (l *Logger) HTTPError(r *http.Request, status int, err error, kv ...any) {
	l.WithContext(r.Context()).Error(
		msg.HTTP,
		append(
			[]zap.Field{
				zap.String(msg.Method, r.Method),
				zap.String(msg.Path, r.URL.Path),
				zap.Int(msg.Status, status),
				zap.Error(err),
			},
			kvToFields(kv...)...,
		)...,
	)
}

// HTTPRequestFinished — a completed HTTP request
func (l *Logger) HTTPRequestFinished(r *http.Request, status int, kv ...any) {
	l.WithContext(r.Context()).Info(
		msg.HTTP,
		append(
			[]zap.Field{
				zap.String(msg.Method, r.Method),
				zap.String(msg.Path, r.URL.Path),
				zap.Int(msg.Status, status),
			},
			kvToFields(kv...)...,
		)...,
	)
}
