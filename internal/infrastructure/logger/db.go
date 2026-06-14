package logger

import (
	msg "template-service/internal/constants/technical"
	"fmt"

	"go.uber.org/zap"
)

// DBError — a database-level error (query, scan, batch).
func (l *Logger) DBError(message string, err error, kv ...any) {
	l.Error(
		msg.DB,
		append(
			[]zap.Field{
				zap.String(msg.MSG, message),
				zap.Error(err),
			},
			kvToFields(kv...)...,
		)...,
	)
}

// WrapDBError wraps a database error with text from the message constants and returns the wrapped error.
func WrapDBError(errFmt string, err error) error {
	return fmt.Errorf(errFmt, err)
}
