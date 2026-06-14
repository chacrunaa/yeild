package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	transportconst "template-service/internal/constants/technical/integrations"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	"template-service/internal/infrastructure/logger/loggertest"
	"testing"

	"github.com/go-playground/form"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithAuthenticated(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("passes through a request with a user context", func(t *testing.T) {
		called := false
		handler := WithAuthenticated(func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withAuthenticatedRequest(httptest.NewRequest(http.MethodGet, "/", nil))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.True(t, called)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestWithAuthenticatedJSON(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()

	t.Run("passes the validated body to the handler", func(t *testing.T) {
		var captured testRequest
		handler := WithAuthenticatedJSON(validate, func(w http.ResponseWriter, r *http.Request, req *testRequest) {
			captured = *req
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withAuthenticatedRequest(httptest.NewRequest(
			http.MethodPost,
			"/",
			strings.NewReader(`{"name":"John Doe","email":"john.doe@example.com"}`),
		))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "John Doe", captured.Name)
		assert.Equal(t, "john.doe@example.com", captured.Email)
	})

	t.Run("rejects an invalid body", func(t *testing.T) {
		handler := WithAuthenticatedJSON(validate, func(w http.ResponseWriter, r *http.Request, req *testRequest) {
			t.Fatal("handler should not be called")
		}, log)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{invalid`))

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestWithAuthenticatedQuery(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()
	dec := decoder.NewFormDecoder(form.NewDecoder(), log)

	t.Run("passes the validated query to the handler", func(t *testing.T) {
		var captured testQueryRequest
		handler := WithAuthenticatedQuery(dec, validate, func(w http.ResponseWriter, r *http.Request, req *testQueryRequest) {
			captured = *req
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withAuthenticatedRequest(httptest.NewRequest(http.MethodGet, "/?page=2&limit=25", nil))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 2, captured.Page)
		assert.Equal(t, 25, captured.Limit)
	})
}

func TestWithCookie(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("passes the prepared cookie to the handler", func(t *testing.T) {
		var captured string

		handler := WithCookie("refresh_token", func(w http.ResponseWriter, r *http.Request, cookie string) {
			captured = cookie
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withCookieValue(httptest.NewRequest(http.MethodPost, "/", nil), "refresh_token", "refresh-value")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "refresh-value", captured)
	})
}

func TestWithAuthenticatedOptionalCookie(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("passes the prepared cookie when it is present", func(t *testing.T) {
		var captured string
		handler := WithAuthenticatedOptionalCookie("refresh_token", func(w http.ResponseWriter, r *http.Request, cookie string) {
			captured = cookie
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withCookieValue(withAuthenticatedRequest(httptest.NewRequest(http.MethodPost, "/", nil)), "refresh_token", "refresh-value")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "refresh-value", captured)
	})

	t.Run("passes the zero value when the cookie is absent", func(t *testing.T) {
		var captured string
		handler := WithAuthenticatedOptionalCookie("refresh_token", func(w http.ResponseWriter, r *http.Request, cookie string) {
			captured = cookie
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withAuthenticatedRequest(httptest.NewRequest(http.MethodPost, "/", nil))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "", captured)
	})
}

func TestWithAuthenticatedHeaderJSON(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()

	t.Run("passes the prepared header and body", func(t *testing.T) {
		expectedID := uuid.New()
		var capturedID uuid.UUID
		var capturedReq testRequest

		handler := WithAuthenticatedHeaderJSON(transportconst.HeaderIdempotencyKey, validate, func(
			w http.ResponseWriter,
			r *http.Request,
			header uuid.UUID,
			req *testRequest,
		) {
			capturedID = header
			capturedReq = *req
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withHeaderValue(withAuthenticatedRequest(httptest.NewRequest(
			http.MethodPost,
			"/",
			strings.NewReader(`{"name":"John Doe","email":"john.doe@example.com"}`),
		)), transportconst.HeaderIdempotencyKey, expectedID)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedID, capturedID)
		assert.Equal(t, "John Doe", capturedReq.Name)
	})
}

func TestWithAuthenticatedPathHeaderJSON(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()

	t.Run("passes the prepared path, header and body", func(t *testing.T) {
		expectedPath := uuid.New()
		expectedHeader := uuid.New()
		var capturedPath uuid.UUID
		var capturedHeader uuid.UUID
		var capturedReq testRequest

		handler := WithAuthenticatedPathHeaderJSON("userId", transportconst.HeaderIdempotencyKey, validate, func(
			w http.ResponseWriter,
			r *http.Request,
			path uuid.UUID,
			header uuid.UUID,
			req *testRequest,
		) {
			capturedPath = path
			capturedHeader = header
			capturedReq = *req
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withHeaderValue(
			withPathValue(
				withAuthenticatedRequest(httptest.NewRequest(
					http.MethodPost,
					"/",
					strings.NewReader(`{"name":"John Doe","email":"john.doe@example.com"}`),
				)),
				"userId",
				expectedPath,
			),
			transportconst.HeaderIdempotencyKey,
			expectedHeader,
		)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedPath, capturedPath)
		assert.Equal(t, expectedHeader, capturedHeader)
		assert.Equal(t, "John Doe", capturedReq.Name)
	})
}

func TestWithAuthenticatedPath(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("passes the prepared path value to the handler", func(t *testing.T) {
		expectedID := uuid.New()
		var captured uuid.UUID

		handler := WithAuthenticatedPath("userId", func(w http.ResponseWriter, r *http.Request, path uuid.UUID) {
			captured = path
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withPathValue(withAuthenticatedRequest(httptest.NewRequest(http.MethodGet, "/", nil)), "userId", expectedID)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedID, captured)
	})

	t.Run("returns a system error when the prepared path is missing", func(t *testing.T) {
		handler := WithAuthenticatedPath("userId", func(w http.ResponseWriter, r *http.Request, path uuid.UUID) {
			t.Fatal("handler should not be called")
		}, log)

		req := withAuthenticatedRequest(httptest.NewRequest(http.MethodGet, "/", nil))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assertAppErrorBusinessCode(t, rec, systemenums.SystemUnknown.Code())
	})
}

func TestWithAuthenticatedPathJSON(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()

	t.Run("passes both the path and the body", func(t *testing.T) {
		expectedID := uuid.New()
		var capturedPath uuid.UUID
		var capturedReq testRequest

		handler := WithAuthenticatedPathJSON("userId", validate, func(
			w http.ResponseWriter,
			r *http.Request,
			path uuid.UUID,
			req *testRequest,
		) {
			capturedPath = path
			capturedReq = *req
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withPathValue(withAuthenticatedRequest(httptest.NewRequest(
			http.MethodPatch,
			"/",
			strings.NewReader(`{"name":"John Doe","email":"john.doe@example.com"}`),
		)), "userId", expectedID)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedID, capturedPath)
		assert.Equal(t, "John Doe", capturedReq.Name)
	})
}

func TestWithAuthenticatedPathQuery(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()
	dec := decoder.NewFormDecoder(form.NewDecoder(), log)

	t.Run("passes both the path and the query", func(t *testing.T) {
		expectedID := uuid.New()
		var capturedPath uuid.UUID
		var capturedReq testQueryRequest

		handler := WithAuthenticatedPathQuery("userId", dec, validate, func(
			w http.ResponseWriter,
			r *http.Request,
			path uuid.UUID,
			req *testQueryRequest,
		) {
			capturedPath = path
			capturedReq = *req
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withPathValue(
			withAuthenticatedRequest(httptest.NewRequest(http.MethodGet, "/?page=3&limit=15", nil)),
			"userId",
			expectedID,
		)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, expectedID, capturedPath)
		assert.Equal(t, 3, capturedReq.Page)
		assert.Equal(t, 15, capturedReq.Limit)
	})
}

func TestWithAuthenticatedPath2(t *testing.T) {
	log := loggertest.NewSilent()

	t.Run("passes both prepared path values", func(t *testing.T) {
		firstID := uuid.New()
		secondID := uuid.New()
		var capturedFirst uuid.UUID
		var capturedSecond uuid.UUID

		handler := WithAuthenticatedPath2("workspaceId", "userId", func(
			w http.ResponseWriter,
			r *http.Request,
			first uuid.UUID,
			second uuid.UUID,
		) {
			capturedFirst = first
			capturedSecond = second
			w.WriteHeader(http.StatusOK)
		}, log)

		req := withPathValue(
			withPathValue(withAuthenticatedRequest(httptest.NewRequest(http.MethodDelete, "/", nil)), "workspaceId", firstID),
			"userId",
			secondID,
		)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, firstID, capturedFirst)
		assert.Equal(t, secondID, capturedSecond)
	})

	t.Run("returns a system error when the second path value is missing", func(t *testing.T) {
		firstID := uuid.New()
		handler := WithAuthenticatedPath2("workspaceId", "userId", func(
			w http.ResponseWriter,
			r *http.Request,
			first uuid.UUID,
			second uuid.UUID,
		) {
			t.Fatal("handler should not be called")
		}, log)

		req := withPathValue(withAuthenticatedRequest(httptest.NewRequest(http.MethodDelete, "/", nil)), "workspaceId", firstID)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assertAppErrorBusinessCode(t, rec, systemenums.SystemUnknown.Code())
	})
}

func withAuthenticatedRequest(req *http.Request) *http.Request {
	ctx := contexthttp.SetUserContext(req.Context(), contexthttp.NewUserContext(
		uuid.New(),
		contexthttp.RoleType("admin"),
		nil,
		map[string]any{},
	))

	return req.WithContext(ctx)
}

func withPathValue[T any](req *http.Request, name string, value T) *http.Request {
	return req.WithContext(contexthttp.SetPathValue(req.Context(), name, value))
}

func withHeaderValue[T any](req *http.Request, name string, value T) *http.Request {
	return req.WithContext(contexthttp.SetHeaderValue(req.Context(), name, value))
}

func withCookieValue[T any](req *http.Request, name string, value T) *http.Request {
	return req.WithContext(contexthttp.SetCookieValue(req.Context(), name, value))
}

func TestWithAuthenticatedJSON_ValidationErrorShape(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()

	handler := WithAuthenticatedJSON(validate, func(w http.ResponseWriter, r *http.Request, req *testRequest) {
		t.Fatal("handler should not be called")
	}, log)

	req := withAuthenticatedRequest(httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(`{"name":"Jo","email":"invalid"}`),
	))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var errResp map[string]any
	err := json.NewDecoder(rec.Body).Decode(&errResp)
	require.NoError(t, err)
}
