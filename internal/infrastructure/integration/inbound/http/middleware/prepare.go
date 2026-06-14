package middleware

import (
	"net/http"
	com "template-service/internal/constants/technical"
	transportconst "template-service/internal/constants/technical/integrations"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	msg "template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	logg "template-service/internal/infrastructure/logger"

	"github.com/go-playground/validator/v10"
)

type AuthHandlerFunc func(w http.ResponseWriter, r *http.Request)

type CookieHandlerFunc[C any] func(w http.ResponseWriter, r *http.Request, cookie C)

type AuthJSONHandlerFunc[T any] func(w http.ResponseWriter, r *http.Request, req *T)

type AuthQueryHandlerFunc[T any] func(w http.ResponseWriter, r *http.Request, req *T)

type AuthCookieHandlerFunc[C any] func(w http.ResponseWriter, r *http.Request, cookie C)

type AuthPathHandlerFunc[P any] func(w http.ResponseWriter, r *http.Request, path P)

type AuthHeaderJSONHandlerFunc[H any, T any] func(
	w http.ResponseWriter,
	r *http.Request,
	header H,
	req *T,
)

type AuthPathJSONHandlerFunc[P any, T any] func(
	w http.ResponseWriter,
	r *http.Request,
	path P,
	req *T,
)

type AuthPathHeaderJSONHandlerFunc[P any, H any, T any] func(
	w http.ResponseWriter,
	r *http.Request,
	path P,
	header H,
	req *T,
)

type AuthPathQueryHandlerFunc[P any, T any] func(
	w http.ResponseWriter,
	r *http.Request,
	path P,
	req *T,
)

type AuthPath2HandlerFunc[A any, B any] func(
	w http.ResponseWriter,
	r *http.Request,
	first A,
	second B,
)

func WithCookie[C any](
	name string,
	handler CookieHandlerFunc[C],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookieValue, ok := requireCookieValue[C](w, r, name, log)
		if !ok {
			return
		}

		handler(w, r, cookieValue)
	}
}

func WithAuthenticated(handler AuthHandlerFunc, log *logg.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
	}
}

func WithAuthenticatedJSON[T any](
	validate *validator.Validate,
	handler AuthJSONHandlerFunc[T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		withValidatedJSONRequest(validate, log, w, r, func(req *T) {
			handler(w, r, req)
		})
	}
}

func WithAuthenticatedQuery[T any](
	decoder decoder.Decoder,
	validate *validator.Validate,
	handler AuthQueryHandlerFunc[T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		withValidatedQueryRequest(decoder, validate, log, w, r, func(req *T) {
			handler(w, r, req)
		})
	}
}

func WithAuthenticatedCookie[C any](
	name string,
	handler AuthCookieHandlerFunc[C],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookieValue, ok := requireCookieValue[C](w, r, name, log)
		if !ok {
			return
		}

		handler(w, r, cookieValue)
	}
}

func WithAuthenticatedOptionalCookie[C any](
	name string,
	handler AuthCookieHandlerFunc[C],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookieValue, _ := getCookieValue[C](r, name)
		handler(w, r, cookieValue)
	}
}

func WithAuthenticatedPath[P any](
	name string,
	handler AuthPathHandlerFunc[P],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pathValue, ok := requirePathValue[P](w, r, name, log)
		if !ok {
			return
		}

		handler(w, r, pathValue)
	}
}

func WithAuthenticatedHeaderJSON[H any, T any](
	name string,
	validate *validator.Validate,
	handler AuthHeaderJSONHandlerFunc[H, T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		headerValue, ok := requireHeaderValue[H](w, r, name, log)
		if !ok {
			return
		}

		withValidatedJSONRequest(validate, log, w, r, func(req *T) {
			handler(w, r, headerValue, req)
		})
	}
}

func WithAuthenticatedPathJSON[P any, T any](
	name string,
	validate *validator.Validate,
	handler AuthPathJSONHandlerFunc[P, T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pathValue, ok := requirePathValue[P](w, r, name, log)
		if !ok {
			return
		}

		withValidatedJSONRequest(validate, log, w, r, func(req *T) {
			handler(w, r, pathValue, req)
		})
	}
}

func WithAuthenticatedPathHeaderJSON[P any, H any, T any](
	pathName string,
	headerName string,
	validate *validator.Validate,
	handler AuthPathHeaderJSONHandlerFunc[P, H, T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pathValue, ok := requirePathValue[P](w, r, pathName, log)
		if !ok {
			return
		}

		headerValue, ok := requireHeaderValue[H](w, r, headerName, log)
		if !ok {
			return
		}

		withValidatedJSONRequest(validate, log, w, r, func(req *T) {
			handler(w, r, pathValue, headerValue, req)
		})
	}
}

func WithAuthenticatedPathQuery[P any, T any](
	name string,
	decoder decoder.Decoder,
	validate *validator.Validate,
	handler AuthPathQueryHandlerFunc[P, T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pathValue, ok := requirePathValue[P](w, r, name, log)
		if !ok {
			return
		}

		withValidatedQueryRequest(decoder, validate, log, w, r, func(req *T) {
			handler(w, r, pathValue, req)
		})
	}
}

func WithAuthenticatedPath2[A any, B any](
	firstName string,
	secondName string,
	handler AuthPath2HandlerFunc[A, B],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		firstValue, ok := requirePathValue[A](w, r, firstName, log)
		if !ok {
			return
		}

		secondValue, ok := requirePathValue[B](w, r, secondName, log)
		if !ok {
			return
		}

		handler(w, r, firstValue, secondValue)
	}
}

func requirePathValue[T any](w http.ResponseWriter, r *http.Request, name string, log *logg.Logger) (T, bool) {
	value, ok := contexthttp.GetPathValue[T](r.Context(), name)
	if !ok {
		var zero T
		log.AppError(msg.LogPreparedPathValueMissing, nil, com.Name, name)
		response.WriteError(w, response.EmitError(systemenums.SystemUnknown))
		return zero, false
	}

	return value, true
}

func requireHeaderValue[T any](w http.ResponseWriter, r *http.Request, name string, log *logg.Logger) (T, bool) {
	value, ok := contexthttp.GetHeaderValue[T](r.Context(), name)
	if !ok {
		var zero T
		log.AppError(msg.LogRequestValueMissing, nil, com.Source, transportconst.RequestValueSourceHeader, com.Name, name)
		response.WriteError(w, response.EmitError(systemenums.SystemUnknown))
		return zero, false
	}

	return value, true
}

func requireCookieValue[T any](w http.ResponseWriter, r *http.Request, name string, log *logg.Logger) (T, bool) {
	value, ok := getCookieValue[T](r, name)
	if !ok {
		var zero T
		log.AppError(msg.LogRequestValueMissing, nil, com.Source, transportconst.RequestValueSourceCookie, com.Name, name)
		response.WriteError(w, response.EmitError(systemenums.SystemUnknown))
		return zero, false
	}

	return value, true
}

func getCookieValue[T any](r *http.Request, name string) (T, bool) {
	return contexthttp.GetCookieValue[T](r.Context(), name)
}
