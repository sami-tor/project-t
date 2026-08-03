package middleware

import (
	"net/http"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/context"
	"github.com/project-t/projectt/internal/uuid"
)

// RequestID returns a Middleware that extracts a request ID from the
// X-Request-ID header. When the header is absent or empty, a new UUIDv7 is
// generated. The request ID is set on the response header and added to the
// request context so downstream handlers can retrieve it via
// context.RequestID.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(constants.HeaderRequestID)
			if id == "" {
				id = uuid.New()
			}

			w.Header().Set(constants.HeaderRequestID, id)

			ctx := context.WithRequestID(r.Context(), id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
