package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	transportconst "template-service/internal/constants/technical/integrations"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	"template-service/internal/infrastructure/integration/inbound/http/dto"
	"template-service/internal/infrastructure/logger/loggertest"
	"template-service/internal/utils"
	"testing"

	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRequestIDPropagator_GeneratesUUID — the middleware generates an id when none exists anywhere.
func TestRequestIDPropagator_GeneratesUUID(t *testing.T) {
	var captured string

	handler := RequestIDPropagator(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := contexthttp.GetRequestID(r.Context())
		require.True(t, ok)
		captured = id
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(rec, req)

	assert.NotEmpty(t, captured)
	assert.Equal(t, captured, rec.Header().Get(transportconst.HeaderXRequestID))
}

// TestRequestIDPropagator_UsesClientHeader — the client-supplied X-Request-ID is used as is.
func TestRequestIDPropagator_UsesClientHeader(t *testing.T) {
	var captured string

	handler := RequestIDPropagator(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := contexthttp.GetRequestID(r.Context())
		captured = id
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(transportconst.HeaderXRequestID, "client-supplied-id")
	handler.ServeHTTP(rec, req)

	assert.Equal(t, "client-supplied-id", captured)
	assert.Equal(t, "client-supplied-id", rec.Header().Get(transportconst.HeaderXRequestID))
}

// TestRequestIDPropagator_PreservesChiRequestID — if the id is already in ctx from chi, use it.
func TestRequestIDPropagator_PreservesChiRequestID(t *testing.T) {
	var captured string

	handler := RequestIDPropagator(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := contexthttp.GetRequestID(r.Context())
		captured = id
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// emulate chi middleware via the same key that chimiddleware.GetReqID reads.
	ctx := context.WithValue(req.Context(), chimiddleware.RequestIDKey, "chi-id")
	handler.ServeHTTP(rec, req.WithContext(ctx))

	assert.Equal(t, "chi-id", captured)
	assert.Equal(t, "chi-id", rec.Header().Get(transportconst.HeaderXRequestID))
}

func TestWithPathValue(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("successfully stores a typed path value in context", func(t *testing.T) {
		expectedID := uuid.New()
		var captured uuid.UUID

		handler := WithPathValue(
			"id",
			utils.ParseUUID,
			systemenums.ValidationFailed,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			value, ok := contexthttp.GetPathValue[uuid.UUID](r.Context(), "id")
			require.True(t, ok)
			captured = value
			w.WriteHeader(http.StatusOK)
		}))

		req := withChiURLParam(httptest.NewRequest(http.MethodGet, "/resources/"+expectedID.String(), nil), "id", expectedID.String())
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedID, captured)
	})

	t.Run("returns a transport error for an invalid path value", func(t *testing.T) {
		handler := WithPathValue(
			"id",
			utils.ParseUUID,
			systemenums.ValidationFailed,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler should not be called")
		}))

		req := withChiURLParam(httptest.NewRequest(http.MethodGet, "/resources/not-a-uuid", nil), "id", "not-a-uuid")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assertAppErrorBusinessCode(t, rec, systemenums.ValidationFailed.Code())
	})
}

func TestWithHeaderValue(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("successfully trims and stores a typed header value", func(t *testing.T) {
		expectedID := uuid.New()
		var captured uuid.UUID

		handler := WithHeaderValue(
			transportconst.HeaderIdempotencyKey,
			utils.ParseUUID,
			systemenums.ValidationInvalidIdempotencyKey,
			systemenums.ValidationInvalidIdempotencyKey,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			value, ok := contexthttp.GetHeaderValue[uuid.UUID](r.Context(), transportconst.HeaderIdempotencyKey)
			require.True(t, ok)
			captured = value
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set(transportconst.HeaderIdempotencyKey, "  "+expectedID.String()+"  ")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedID, captured)
	})

	t.Run("returns a missing error when the header is absent", func(t *testing.T) {
		handler := WithHeaderValue(
			transportconst.HeaderIdempotencyKey,
			utils.ParseUUID,
			systemenums.ValidationInvalidIdempotencyKey,
			systemenums.ValidationInvalidIdempotencyKey,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler should not be called")
		}))

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assertAppErrorBusinessCode(t, rec, systemenums.ValidationInvalidIdempotencyKey.Code())
	})
}

func TestWithCookieValue(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("successfully trims and stores a cookie value", func(t *testing.T) {
		var captured string

		handler := WithCookieValue(
			"refresh_token",
			utils.ParseRequiredTrimmedString,
			systemenums.ValidationFailed,
			systemenums.ValidationFailed,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			value, ok := contexthttp.GetCookieValue[string](r.Context(), "refresh_token")
			require.True(t, ok)
			captured = value
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "  refresh-value  "})
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "refresh-value", captured)
	})

	t.Run("returns a missing error when the cookie is absent", func(t *testing.T) {
		handler := WithCookieValue(
			"refresh_token",
			utils.ParseRequiredTrimmedString,
			systemenums.ValidationFailed,
			systemenums.ValidationFailed,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler should not be called")
		}))

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assertAppErrorBusinessCode(t, rec, systemenums.ValidationFailed.Code())
	})
}

func TestWithOptionalCookieValue(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("stores the cookie value when the cookie is present", func(t *testing.T) {
		var captured string

		handler := WithOptionalCookieValue(
			"refresh_token",
			utils.ParseRequiredTrimmedString,
			systemenums.ValidationFailed,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			value, ok := contexthttp.GetCookieValue[string](r.Context(), "refresh_token")
			require.True(t, ok)
			captured = value
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "  refresh-value  "})
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "refresh-value", captured)
	})

	t.Run("passes through a request without a cookie", func(t *testing.T) {
		handler := WithOptionalCookieValue(
			"refresh_token",
			utils.ParseRequiredTrimmedString,
			systemenums.ValidationFailed,
			log,
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, ok := contexthttp.GetCookieValue[string](r.Context(), "refresh_token")
			assert.False(t, ok)
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func assertAppErrorBusinessCode(t *testing.T, rec *httptest.ResponseRecorder, expectedCode string) {
	t.Helper()

	var errResp dto.ErrorResponse
	err := json.NewDecoder(rec.Body).Decode(&errResp)
	require.NoError(t, err)
	require.NotNil(t, errResp.Error)
	assert.Equal(t, expectedCode, errResp.Error.BusinessError.Code)
}

func withChiURLParam(req *http.Request, key, value string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add(key, value)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	return req.WithContext(ctx)
}
