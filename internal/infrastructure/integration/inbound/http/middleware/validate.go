package middleware

import (
	com "template-service/internal/constants/technical"
	systemconst "template-service/internal/constants/technical/system/enums"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	msg "template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	logg "template-service/internal/infrastructure/logger"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"
)

// HandlerFunc — a typed HTTP handler
// that receives an already validated request.
type HandlerFunc[T any] func(w http.ResponseWriter, r *http.Request, req *T)

type QueryHandlerFunc[T any] func(w http.ResponseWriter, r *http.Request, req *T)

// WithValidatedJSON wraps an HTTP handler,
// decoding and validating the JSON request.
// On error, it produces a proper HTTP response.
func WithValidatedJSON[T any](validate *validator.Validate, handler HandlerFunc[T], log *logg.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		withValidatedJSONRequest(validate, log, w, r, func(req *T) {
			handler(w, r, req)
		})
	}
}

func WithValidatedQuery[T any](
	decoder decoder.Decoder,
	validate *validator.Validate,
	handler QueryHandlerFunc[T],
	log *logg.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		withValidatedQueryRequest(decoder, validate, log, w, r, func(req *T) {
			handler(w, r, req)
		})
	}
}

func withValidatedJSONRequest[T any](
	validate *validator.Validate,
	log *logg.Logger,
	w http.ResponseWriter,
	r *http.Request,
	handler func(req *T),
) {
	var req T

	jsonDecoder := json.NewDecoder(r.Body)
	jsonDecoder.DisallowUnknownFields()

	if err := jsonDecoder.Decode(&req); err != nil {
		log.AppError(msg.LogInvalidJSONBody, err)
		response.WriteError(w, response.EmitError(systemenums.InvalidJSONBody))
		return
	}

	if err := jsonDecoder.Decode(&struct{}{}); err != io.EOF {
		log.AppError(msg.LogInvalidJSONBody, err)
		response.WriteError(w, response.EmitError(systemenums.InvalidJSONBody))
		return
	}

	if err := validate.Struct(req); err != nil {
		if !writeValidationErrors(w, log, err) {
			response.WriteError(w, response.EmitError(systemenums.ValidationFailed))
		}
		return
	}

	handler(&req)
}

func withValidatedQueryRequest[T any](
	decoder decoder.Decoder,
	validate *validator.Validate,
	log *logg.Logger,
	w http.ResponseWriter,
	r *http.Request,
	handler func(req *T),
) {
	var req T

	if err := decoder.DecodeQuery(r, &req); err != nil {
		log.AppError(msg.LogInvalidQueryParams, err)

		items := []response.ValidationErrorItem{
			{
				Field:   "query_params",
				Message: fmt.Sprintf(msg.ValidationQueryDecodeFailedFmt, err.Error()),
				Tag:     "decode",
			},
		}

		response.WriteError(w, response.EmitErrorWithDetails(systemenums.ValidationFailed, items))
		return
	}

	if err := validate.Struct(req); err != nil {
		if !writeValidationErrors(w, log, err) {
			response.WriteError(w, response.EmitError(systemenums.ValidationFailed))
		}
		return
	}

	handler(&req)
}

func writeValidationErrors(w http.ResponseWriter, log *logg.Logger, err error) bool {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		log.AppError(msg.LogValidationError, err)
		return false
	}

	items := make([]response.ValidationErrorItem, 0, len(validationErrors))
	for _, ve := range validationErrors {
		log.AppWarn(msg.LogValidationFieldFailed, com.Field, ve.Field(), com.Role, ve.Tag(), com.Value, ve.Value())
		items = append(items, response.ValidationErrorItem{
			Field:   ve.Field(),
			Message: systemconst.ValidationTag(ve.Tag()).Message(ve.Param()),
			Tag:     ve.Tag(),
			Param:   ve.Param(),
		})
	}

	response.WriteError(w, response.EmitErrorWithDetails(systemenums.ValidationFailed, items))
	return true
}
