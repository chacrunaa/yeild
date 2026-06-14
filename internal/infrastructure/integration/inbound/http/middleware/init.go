package middleware

import (
	msg "template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/infrastructure/validate"
)

// Container aggregates the application's HTTP middleware.
// It is used to process
// incoming HTTP requests.
type Container struct {
	validator *validate.Validator
	logger    *logger.Logger
	decoder   decoder.Decoder
}

// InitHttpMiddleware initializes the HTTP middleware container.
// It creates and wires up the HTTP transport middleware.
func InitHttpMiddleware(
	log *logger.Logger,
	dec decoder.Decoder,
	validator *validate.Validator,
) *Container {
	log.Info(msg.HTTPMiddlewareInitStartedLog)

	container := &Container{
		validator: validator,
		logger:    log,
		decoder:   dec,
	}

	log.Info(msg.HTTPMiddlewareInitCompletedLog)

	return container
}

func (m *Container) Validator() *validate.Validator {
	return m.validator
}

func (m *Container) Logger() *logger.Logger {
	return m.logger
}

func (m *Container) Decoder() decoder.Decoder {
	return m.decoder
}
