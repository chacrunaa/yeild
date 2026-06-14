package logger

import (
	msg "template-service/internal/constants/technical"

	"go.uber.org/zap"
)

// AppInfo — business information
func (l *Logger) AppInfo(message string, kv ...any) {
	l.Info(
		msg.APP,
		append(
			[]zap.Field{zap.String(msg.MSG, message)},
			kvToFields(kv...)...,
		)...,
	)
}

// AppWarn — business warnings
func (l *Logger) AppWarn(message string, kv ...any) {
	l.Warn(
		msg.APP,
		append(
			[]zap.Field{
				zap.String(msg.MSG, message),
			},
			kvToFields(kv...)...,
		)...,
	)
}

// AppError — business errors
func (l *Logger) AppError(message string, err error, kv ...any) {
	l.Error(
		msg.APP,
		append(
			[]zap.Field{
				zap.String(msg.MSG, message),
				zap.Error(err),
			},
			kvToFields(kv...)...,
		)...,
	)
}
