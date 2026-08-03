package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recovery returns a Middleware that recovers from panics in downstream
// handlers. When a panic occurs, it logs the panic value and stack trace at the
// Error level and writes a 500 Internal Server Error response. When logger is
// nil, the panic is still recovered but not logged.
func Recovery(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rv := recover(); rv != nil {
					if logger != nil {
						logger.Error("panic recovered",
							"error", rv,
							"method", r.Method,
							"path", r.URL.Path,
							"stack", string(debug.Stack()),
						)
					}
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
