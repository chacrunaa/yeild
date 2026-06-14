package middleware

import (
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/integration/inbound/http/dto"
	"template-service/internal/infrastructure/logger/loggertest"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/form"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testRequest struct {
	Name  string `json:"name" validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
}

type testQueryRequest struct {
	Page  int `form:"page" validate:"min=1"`
	Limit int `form:"limit" validate:"min=1,max=100"`
}

func TestWithValidatedJSON(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()

	handler := HandlerFunc[testRequest](func(w http.ResponseWriter, r *http.Request, req *testRequest) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	wrapped := WithValidatedJSON(validate, handler, log)

	t.Run("successful validation", func(t *testing.T) {
		body := `{"name": "John Doe", "email": "john.doe@example.com"}`
		req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		body := `{"name": "John Doe",`
		req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("unknown fields", func(t *testing.T) {
		body := `{"name": "John Doe", "email": "john.doe@example.com", "extra": "field"}`
		req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("trailing garbage after JSON", func(t *testing.T) {
		body := `{"name": "John Doe", "email": "john.doe@example.com"}trailing`
		req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		body := `{"name": "Jo", "email": "not-an-email"}`
		req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)

		var errResp dto.ErrorResponse
		err := json.NewDecoder(recorder.Body).Decode(&errResp)
		require.NoError(t, err)

		details, ok := errResp.Error.Details.([]any)
		require.True(t, ok)
		require.Len(t, details, 2)
	})
}

func TestWithValidatedQuery(t *testing.T) {
	validate := validator.New()
	log := loggertest.NewSilent()
	dec := decoder.NewFormDecoder(form.NewDecoder(), log)

	handler := QueryHandlerFunc[testQueryRequest](func(w http.ResponseWriter, r *http.Request, req *testQueryRequest) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	wrapped := WithValidatedQuery(dec, validate, handler, log)

	t.Run("successful validation", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/validate?page=1&limit=20", nil)
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/validate?page=0&limit=200", nil)
		recorder := httptest.NewRecorder()

		wrapped.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)

		var errResp dto.ErrorResponse
		err := json.NewDecoder(recorder.Body).Decode(&errResp)
		require.NoError(t, err)

		details, ok := errResp.Error.Details.([]any)
		require.True(t, ok)
		require.Len(t, details, 2)
	})
}
