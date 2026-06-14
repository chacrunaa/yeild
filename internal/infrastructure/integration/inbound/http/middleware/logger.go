package middleware

import (
	com "template-service/internal/constants/technical"
	msg "template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/logger"
	"net/http"
	"strings"
	"time"
)

// responseWriter wraps http.ResponseWriter
// to capture the HTTP response status.
type responseWriter struct {
	http.ResponseWriter
	status int
}

// AccessLogger returns middleware for logging HTTP requests.
// It logs the method, path, status, duration, and client IP.
func AccessLogger(log *logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := &responseWriter{
				ResponseWriter: w,
				status:         http.StatusOK,
			}

			next.ServeHTTP(ww, r)

			remoteIP := getRemoteIP(r)

			log.WithContext(r.Context()).AppInfo(
				msg.HTTPAccessLog,
				com.Method, r.Method,
				com.Path, r.URL.Path,
				com.Status, ww.status,
				com.LatencyMs, time.Since(start).Milliseconds(),
				com.RemoteIP, remoteIP,
			)
		})
	}
}

// getRemoteIP extracts the client's real IP address, taking proxy servers into account.
func getRemoteIP(r *http.Request) string {
	if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
		// X-Forwarded-For may contain a list of IPs: client, proxy1, proxy2
		// Take the very first (leftmost) IP
		ips := strings.Split(forwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	return r.RemoteAddr
}

// WriteHeader captures the HTTP response status.
func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Write records the default status if the handler did not call WriteHeader explicitly.
func (w *responseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}

	return w.ResponseWriter.Write(data)
}
