package logger

import (
	"log"

	"go.uber.org/zap"
)

// Logger wraps zap.Logger.
// Used as the single application logger.
type Logger struct {
	*zap.Logger
}

// New creates and initializes a zap logger.
// The logging mode depends on the environment (prod / dev).
func New(env string) (*Logger, error) {
	log.Println("Initializing logger")

	var l *zap.Logger
	var err error

	if env == "prod" {
		log.Println("Logger mode: production")
		l, err = zap.NewProduction()
	} else {
		log.Println("Logger mode: development")
		l, err = zap.NewDevelopment()
	}

	if err != nil {
		log.Println("Failed to initialize logger")
		return nil, err
	}

	log.Println("Logger initialized successfully")
	return &Logger{Logger: l}, nil
}

// MustInit creates a logger and aborts the application on error.
// Used at the bootstrap stage.
func MustInit(env string) *Logger {
	l, err := New(env)
	if err != nil {
		panic(err)
	}
	return l
}

// kvToFields converts key-value arguments into zap.Field
func kvToFields(kv ...any) []zap.Field {
	if len(kv)%2 != 0 {
		panic("logg: odd number of key-value arguments")
	}

	fields := make([]zap.Field, 0, len(kv)/2)

	for i := 0; i < len(kv); i += 2 {
		key, ok := kv[i].(string)
		if !ok {
			panic("logg: key must be a string")
		}

		fields = append(fields, zap.Any(key, kv[i+1]))
	}

	return fields
}
