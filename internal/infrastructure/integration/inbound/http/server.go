package http

import (
	"context"
	config "template-service/internal/bootstrap/data"
	com "template-service/internal/constants/technical"
	"template-service/internal/infrastructure/logger"
	"errors"
	"log"
	"net/http"
	"time"
)

// StartHTTPServer initializes and starts the application's HTTP server.
// The server is started in a separate goroutine and returns *http.Server
// for a subsequent graceful shutdown.
func StartHTTPServer(cfg config.Config, r http.Handler, logg *logger.Logger) *http.Server {
	logg.AppInfo("Initializing HTTP server")

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	logg.AppInfo("Preparing to start HTTP server on port", com.Port, cfg.Server.Port)

	go func() {
		logg.AppInfo("HTTP server starts listening on port", com.Port, cfg.Server.Port)

		if err := server.ListenAndServe(); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				log.Println("HTTP server stopped gracefully")
				return
			}

			logg.Fatal("Critical HTTP server error")
		}
	}()

	return server
}

// ShutdownHTTPServer gracefully stops the HTTP server.
// It gives active requests time to complete.
func ShutdownHTTPServer(server *http.Server, logg *logger.Logger) {
	logg.AppInfo("Shutting down HTTP server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logg.AppError("Error while shutting down HTTP server:", err)
	}

	logg.AppInfo("HTTP server stopped")
}
