package http

import (
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/integration/inbound/http/handlers"
	"template-service/internal/infrastructure/integration/inbound/http/middleware"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/infrastructure/validate"
	"template-service/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Container aggregates HTTP middleware and handlers.
// It is used to assemble
// the application's HTTP transport layer.
type Container struct {
	middleware *middleware.Container
	handlers   *handlers.Handlers
}

// InitHttpContainer initializes the application's HTTP container.
// It assembles the middleware and handlers for the HTTP transport.
func InitHttpContainer(
	log *logger.Logger,
	dec decoder.Decoder,
	validator *validate.Validator,
	services *service.ServicesContainer,
	db *pgxpool.Pool,
) *Container {
	log.Info("Started initialization of the HTTP container")

	httpMiddleware := middleware.InitHttpMiddleware(log, dec, validator)
	httpHandlers := handlers.InitHandlers(log, services, db)

	container := &Container{
		middleware: httpMiddleware,
		handlers:   httpHandlers,
	}

	log.Info("HTTP container initialized successfully")

	return container
}

func (h *Container) Middleware() *middleware.Container {
	return h.middleware
}

func (h *Container) Handlers() *handlers.Handlers {
	return h.handlers
}
