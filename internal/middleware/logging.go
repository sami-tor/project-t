package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/project-t/projectt/internal/context"
)

// statusRecorder wraps http.ResponseWriter to capture the status code written
// by downstream handlers.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader captures the status code and delegates to the embedded
// ResponseWriter.
func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Logging returns a Middleware that logs each request's method, path, status
// code, duration, and request ID at the Info level. When logger is nil, a
// no-op handler is used (the middleware still passes requests through but does
// not log).
func Logging(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			duration := time.Since(start)
			requestID := context.RequestID(r.Context())

			attrs := []any{
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", duration.Milliseconds(),
				"request_id", requestID,
			}

			if logger != nil {
				logger.Info("http request", attrs...)
			}
		})
	}
}
