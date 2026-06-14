package middleware

import (
	"net/http"

	"github.com/rs/cors"
)

// CORS returns middleware for handling CORS requests.
// It allows requests from the origins specified in the configuration.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	return corsHandler.Handler
}
