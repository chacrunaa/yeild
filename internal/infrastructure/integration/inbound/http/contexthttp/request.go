package contexthttp

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type requestIDKeyType struct{}
type pathValuesKeyType struct{}
type headerValuesKeyType struct{}
type cookieValuesKeyType struct{}

var (
	requestIDKey    = requestIDKeyType{}
	pathValuesKey   = pathValuesKeyType{}
	headerValuesKey = headerValuesKeyType{}
	cookieValuesKey = cookieValuesKeyType{}
)

// SetRequestID stores the request_id in context.
func SetRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// GetRequestID retrieves the request_id from context.
func GetRequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	if !ok || id == "" {
		return "", false
	}
	return id, true
}

// SetPathValue stores a prepared path value in the request context.
func SetPathValue[T any](ctx context.Context, name string, value T) context.Context {
	return setNamedRequestValue(ctx, pathValuesKey, name, value)
}

// GetPathValue retrieves a prepared path value from the request context.
func GetPathValue[T any](ctx context.Context, name string) (T, bool) {
	return getNamedRequestValue[T](ctx, pathValuesKey, name)
}

// SetHeaderValue stores a prepared header value in the request context.
func SetHeaderValue[T any](ctx context.Context, name string, value T) context.Context {
	return setNamedRequestValue(ctx, headerValuesKey, name, value)
}

// GetHeaderValue retrieves a prepared header value from the request context.
func GetHeaderValue[T any](ctx context.Context, name string) (T, bool) {
	return getNamedRequestValue[T](ctx, headerValuesKey, name)
}

// SetCookieValue stores a prepared cookie value in the request context.
func SetCookieValue[T any](ctx context.Context, name string, value T) context.Context {
	return setNamedRequestValue(ctx, cookieValuesKey, name, value)
}

// GetCookieValue retrieves a prepared cookie value from the request context.
func GetCookieValue[T any](ctx context.Context, name string) (T, bool) {
	return getNamedRequestValue[T](ctx, cookieValuesKey, name)
}

// RequireUserID extracts the authenticated user's userID
// and writes a transport error itself if the context is missing.
func RequireUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userCtx, ok := RequireUserContext(w, r)
	if !ok {
		return uuid.Nil, false
	}

	return userCtx.GetUserID(), true
}

func setNamedRequestValue[T any](ctx context.Context, key any, name string, value T) context.Context {
	values, _ := ctx.Value(key).(map[string]any)
	cloned := make(map[string]any, len(values)+1)
	for existingName, existingValue := range values {
		cloned[existingName] = existingValue
	}
	cloned[name] = value
	return context.WithValue(ctx, key, cloned)
}

func getNamedRequestValue[T any](ctx context.Context, key any, name string) (T, bool) {
	var zero T

	values, ok := ctx.Value(key).(map[string]any)
	if !ok {
		return zero, false
	}

	value, ok := values[name]
	if !ok {
		return zero, false
	}

	typedValue, ok := value.(T)
	if !ok {
		return zero, false
	}

	return typedValue, true
}
