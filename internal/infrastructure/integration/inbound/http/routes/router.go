package routes

import (
	_ "template-service/docs"
	"net/http"

	"template-service/internal/infrastructure/integration/inbound/http/handlers"
	"template-service/internal/infrastructure/integration/inbound/http/handlers/system"
	middlewareapp "template-service/internal/infrastructure/integration/inbound/http/middleware"
	"template-service/internal/infrastructure/integration/inbound/http/routes/domains"

	"github.com/go-chi/chi/v5"
	middlewarecore "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewRouter assembles the application's root HTTP router and registers all middleware and domain routes.
func NewRouter(
	handlers *handlers.Handlers,
	middleware *middlewareapp.Container,
	authCookieName string,
	corsAllowedOrigins []string,
	swaggerEnabled bool,
) http.Handler {
	middleware.Logger().AppInfo("Route: HTTP router assembly started")

	r := chi.NewRouter()
	middleware.Logger().AppInfo("Route: Registering global middleware")
	registerMiddlewareRoutes(r, middleware, corsAllowedOrigins)

	middleware.Logger().AppInfo("Route: Registering system routes")
	registerSystemRoutes(r, handlers.System())

	if swaggerEnabled {
		middleware.Logger().AppInfo("Route: Registering swagger routes")
		registerSwaggerRoutes(r)
	} else {
		middleware.Logger().AppInfo("Route: Swagger routes disabled by configuration")
	}

	middleware.Logger().AppInfo("Route: Registering API routes")
	registerAPIRoutes(r, handlers, middleware, authCookieName)

	middleware.Logger().AppInfo("Route: HTTP router assembled successfully")
	return r
}

// registerMiddlewareRoutes wires up the common middleware for all HTTP requests.
func registerMiddlewareRoutes(r chi.Router, middleware *middlewareapp.Container, corsAllowedOrigins []string) {
	middleware.Logger().AppInfo("Route: Attaching RequestID middleware")
	r.Use(middlewarecore.RequestID)
	middleware.Logger().AppInfo("Route: Attaching RequestIDPropagator middleware")
	r.Use(middlewareapp.RequestIDPropagator)
	middleware.Logger().AppInfo("Route: Attaching RealIP middleware")
	r.Use(middlewarecore.RealIP)
	middleware.Logger().AppInfo("Route: Attaching Recoverer middleware")
	r.Use(middlewarecore.Recoverer)
	middleware.Logger().AppInfo("Route: Attaching AccessLogger middleware")
	r.Use(middlewareapp.AccessLogger(middleware.Logger()))
	middleware.Logger().AppInfo("Route: Attaching CORS middleware", "allowed_origins_count", len(corsAllowedOrigins))
	r.Use(middlewareapp.CORS(corsAllowedOrigins))
}

// registerSwaggerRoutes registers the public swagger endpoints.
func registerSwaggerRoutes(r chi.Router) {
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/api/swagger/*", httpSwagger.WrapHandler)
}

// registerSystemRoutes registers the system endpoints (/health — without authorization).
func registerSystemRoutes(r chi.Router, handlers *system.SystemHandlers) {
	r.Get("/livez", handlers.Health().Live)
	r.Get("/readyz", handlers.Health().Ready)
	r.Get("/health", handlers.Health().Check)
}

// registerAPIRoutes registers all API endpoints: public and private.
func registerAPIRoutes(r chi.Router, handlers *handlers.Handlers, middleware *middlewareapp.Container, authCookieName string) {
	r.Route("/api/v1", func(r chi.Router) {
		middleware.Logger().AppInfo("Route: Registering example domain routes")
		domains.RegisterExampleRoutes(r, handlers.ApiV1().Example(), middleware)
		middleware.Logger().AppInfo("Route: Registering runtime domain routes")
		domains.RegisterRuntimeRoutes(r, handlers.ApiV1().Runtime(), middleware)
	})
}
