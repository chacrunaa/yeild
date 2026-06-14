package middleware

import (
	com "template-service/internal/constants/technical"
	transportconst "template-service/internal/constants/technical/integrations"
	"net/http"
	"net/http/httptest"
	"testing"

	"template-service/internal/infrastructure/logger/loggertest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAccessLogger_EmitsLatencyMsAndRequestID — AccessLogger writes latency_ms and picks up request_id from ctx.
func TestAccessLogger_EmitsLatencyMsAndRequestID(t *testing.T) {
	log, core := loggertest.NewLogger()

	chain := RequestIDPropagator(AccessLogger(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/foo", nil)
	req.Header.Set(transportconst.HeaderXRequestID, "req-42")
	chain.ServeHTTP(rec, req)

	entries := core.Snapshot()
	require.Len(t, entries, 1)

	fields := entries[0].Fields
	assert.Equal(t, "GET", fields[com.Method])
	assert.Equal(t, "/api/v1/foo", fields[com.Path])
	assert.Equal(t, int64(http.StatusTeapot), fields[com.Status])
	assert.Equal(t, "req-42", fields[com.RequestID])

	latency, ok := fields[com.LatencyMs].(int64)
	require.True(t, ok, "latency_ms should be int64 milliseconds")
	assert.GreaterOrEqual(t, latency, int64(0))
}

func TestResponseWriterWriteHeader(t *testing.T) {
	recorder := newTestResponseWriter()
	writer := &responseWriter{ResponseWriter: recorder}

	writer.WriteHeader(http.StatusCreated)

	assert.Equal(t, http.StatusCreated, writer.status)
	assert.Equal(t, http.StatusCreated, recorder.statusCode)
}

func TestResponseWriterWriteSetsDefaultStatus(t *testing.T) {
	recorder := newTestResponseWriter()
	writer := &responseWriter{ResponseWriter: recorder}

	n, err := writer.Write([]byte("payload"))

	assert.NoError(t, err)
	assert.Equal(t, len("payload"), n)
	assert.Equal(t, http.StatusOK, writer.status)
	assert.Equal(t, "payload", recorder.body)
}

type testResponseWriter struct {
	header     http.Header
	statusCode int
	body       string
}

func newTestResponseWriter() *testResponseWriter {
	return &testResponseWriter{
		header: make(http.Header),
	}
}

func (w *testResponseWriter) Header() http.Header {
	return w.header
}

func (w *testResponseWriter) Write(data []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}

	w.body += string(data)
	return len(data), nil
}

func (w *testResponseWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
}
