package middleware

import (
	"context"
	technical "template-service/internal/constants/technical"
	transportconst "template-service/internal/constants/technical/integrations"
	msg "template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	logg "template-service/internal/infrastructure/logger"
	"net/http"
	"strings"

	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// RequestValueParser converts a raw transport value into a typed value.
type RequestValueParser[T any] func(raw string) (T, error)

// RequestIDPropagator puts request_id into the context and the response header.
func RequestIDPropagator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := chimiddleware.GetReqID(r.Context())
		if id == "" {
			id = r.Header.Get(transportconst.HeaderXRequestID)
		}
		if id == "" {
			id = uuid.NewString()
		}

		w.Header().Set(transportconst.HeaderXRequestID, id)
		ctx := contexthttp.SetRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// WithPathValue prepares the path parameter before entering the handler and stores it in the request context.
func WithPathValue[T any](
	name string,
	parse RequestValueParser[T],
	invalidErr technical.ErrorInfo,
	log *logg.Logger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawValue := chi.URLParam(r, name)

			value, err := parse(rawValue)
			if err != nil {
				log.AppWarn(msg.LogPathParamValidationFailed, technical.Name, name, technical.Source, transportconst.RequestValueSourcePath, technical.Value, rawValue, technical.Error, err)
				response.WriteError(w, response.EmitError(invalidErr))
				return
			}

			ctx := contexthttp.SetPathValue(r.Context(), name, value)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WithHeaderValue prepares the header value before entering the handler and stores it in the request context.
func WithHeaderValue[T any](
	name string,
	parse RequestValueParser[T],
	missingErr technical.ErrorInfo,
	invalidErr technical.ErrorInfo,
	log *logg.Logger,
) func(http.Handler) http.Handler {
	return withRequestStringValue(
		func(r *http.Request) (string, bool) {
			value := strings.TrimSpace(r.Header.Get(name))
			return value, value != ""
		},
		func(ctx context.Context, value T) context.Context {
			return contexthttp.SetHeaderValue(ctx, name, value)
		},
		transportconst.RequestValueSourceHeader,
		name,
		parse,
		missingErr,
		invalidErr,
		log,
	)
}

// WithCookieValue prepares the cookie value before entering the handler and stores it in the request context.
func WithCookieValue[T any](
	name string,
	parse RequestValueParser[T],
	missingErr technical.ErrorInfo,
	invalidErr technical.ErrorInfo,
	log *logg.Logger,
) func(http.Handler) http.Handler {
	return withRequestStringValue(
		func(r *http.Request) (string, bool) {
			cookie, err := r.Cookie(name)
			if err != nil {
				return "", false
			}

			value := strings.TrimSpace(cookie.Value)
			return value, value != ""
		},
		func(ctx context.Context, value T) context.Context {
			return contexthttp.SetCookieValue(ctx, name, value)
		},
		transportconst.RequestValueSourceCookie,
		name,
		parse,
		missingErr,
		invalidErr,
		log,
	)
}

// WithOptionalCookieValue prepares the cookie value before entering the handler and stores it in the request context
// if the cookie is present and non-empty after trimming. If the cookie is absent, the request is passed through.
func WithOptionalCookieValue[T any](
	name string,
	parse RequestValueParser[T],
	invalidErr technical.ErrorInfo,
	log *logg.Logger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(name)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			rawValue := strings.TrimSpace(cookie.Value)
			if rawValue == "" {
				next.ServeHTTP(w, r)
				return
			}

			value, parseErr := parse(rawValue)
			if parseErr != nil {
				log.AppWarn(msg.LogRequestValueValidationFailed, technical.Source, transportconst.RequestValueSourceCookie, technical.Name, name, technical.Value, rawValue, technical.Error, parseErr)
				response.WriteError(w, response.EmitError(invalidErr))
				return
			}

			ctx := contexthttp.SetCookieValue(r.Context(), name, value)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func withRequestStringValue[T any](
	extract func(*http.Request) (string, bool),
	store func(context.Context, T) context.Context,
	sourceType string,
	name string,
	parse RequestValueParser[T],
	missingErr technical.ErrorInfo,
	invalidErr technical.ErrorInfo,
	log *logg.Logger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawValue, ok := extract(r)
			if !ok {
				log.AppWarn(msg.LogRequestValueMissing, technical.Source, sourceType, technical.Name, name)
				response.WriteError(w, response.EmitError(missingErr))
				return
			}

			value, err := parse(rawValue)
			if err != nil {
				log.AppWarn(msg.LogRequestValueValidationFailed, technical.Source, sourceType, technical.Name, name, technical.Value, rawValue, technical.Error, err)
				response.WriteError(w, response.EmitError(invalidErr))
				return
			}

			ctx := store(r.Context(), value)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
