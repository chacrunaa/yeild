package http

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/integration/inbound/http/routes"
	"template-service/internal/infrastructure/logger"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func StartServer(cfg config.Config, container *Container, logg *logger.Logger) {
	router := routes.NewRouter(
		container.Handlers(),
		container.Middleware(),
		cfg.Auth.Cookie.Name,
		cfg.CORS.AllowedOrigins,
		cfg.Swagger.Enabled,
	)
	runHTTPWithShutdown(cfg, router, logg)
}

// RunHTTPWithShutdown starts the HTTP server
// and gracefully shuts it down on signal.
func runHTTPWithShutdown(cfg config.Config, routs http.Handler, logg *logger.Logger) {
	server := StartHTTPServer(cfg, routs, logg)
	waitForShutdownSignal()
	ShutdownHTTPServer(server, logg)
}

// waitForShutdownSignal blocks execution
// until a SIGINT or SIGTERM is received.
func waitForShutdownSignal() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	sig := <-quit
	log.Println("shutdown signal received:", sig)
}
