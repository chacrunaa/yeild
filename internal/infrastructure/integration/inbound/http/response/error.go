package response

import (
	enumdomains "template-service/internal/constants/technical"
	"template-service/internal/infrastructure/integration/inbound/http/dto"
	"errors"
)

// EmitError is the sole constructor for AppError from a registry entry.
func EmitError(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return &dto.AppError{
		Code:          errorInfo.HTTPStatus(),
		BusinessError: businessErrorFrom(errorInfo),
	}
}

// EmitErrorWithDetails is the same as EmitError but adds a details payload.
func EmitErrorWithDetails(errorInfo enumdomains.ErrorInfo, details any) *dto.AppError {
	err := EmitError(errorInfo)
	err.Details = details
	return err
}

// NewBusinessError builds only the BusinessError part of the response.
func NewBusinessError(errorInfo enumdomains.ErrorInfo) *dto.BusinessError {
	be := businessErrorFrom(errorInfo)
	return &be
}

// EnsureAppError guarantees that the returned error is of type *dto.AppError.
func EnsureAppError(err error, fallback enumdomains.ErrorInfo) error {
	if err == nil {
		return nil
	}
	var appErr *dto.AppError
	if errors.As(err, &appErr) {
		return err
	}
	return EmitError(fallback)
}

// NewError creates an AppError with an arbitrary HTTP status.
func NewError(httpStatus int, errorInfo enumdomains.ErrorInfo) *dto.AppError {
	appErr := EmitError(errorInfo)
	appErr.Code = httpStatus
	return appErr
}

// NewBadRequest creates an AppError with HTTP 400.
func NewBadRequest(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return EmitError(errorInfo)
}

// NewNotFound creates an AppError with HTTP 404.
func NewNotFound(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return EmitError(errorInfo)
}

// NewForbidden creates an AppError with HTTP 403.
func NewForbidden(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return EmitError(errorInfo)
}

// NewConflict creates an AppError with HTTP 409.
func NewConflict(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return EmitError(errorInfo)
}

// NewInternalServerError creates an AppError with HTTP 500.
func NewInternalServerError(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return EmitError(errorInfo)
}

// NewUnprocessableEntity creates an AppError with HTTP 422.
func NewUnprocessableEntity(errorInfo enumdomains.ErrorInfo) *dto.AppError {
	return EmitError(errorInfo)
}

// businessErrorFrom copies the ErrorInfo fields into the BusinessError DTO.
func businessErrorFrom(errorInfo enumdomains.ErrorInfo) dto.BusinessError {
	return dto.BusinessError{
		Code:      errorInfo.Code(),
		Title:     errorInfo.Title(),
		Message:   errorInfo.Message(),
		Retryable: errorInfo.Retryable(),
		Severity:  errorInfo.Severity(),
	}
}
