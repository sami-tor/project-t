// Package request provides helpers for extracting common values from
// http.Request objects in Project-T services: JSON body parsing, request ID
// extraction and generation, client IP resolution, and path parameter lookup.
//
// It integrates with the internal json, validation, constants, and uuid
// packages so that request handling follows consistent project conventions
// for size limits, header names, and ID formats.
package request

import (
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/json"
	"github.com/project-t/projectt/internal/uuid"
	"github.com/project-t/projectt/internal/validation"
)

// ParseJSONBody reads the request body, validates its size against maxBytes,
// and decodes it as JSON into dst. A non-positive maxBytes defaults to
// constants.DefaultMaxRequestBodyBytes. The body is fully read into memory
// before decoding so that ValidateRequestSize can enforce the limit. The
// request body is closed after reading.
func ParseJSONBody(r *http.Request, dst any, maxBytes int) error {
	if r == nil {
		return errNilRequest()
	}
	if maxBytes <= 0 {
		maxBytes = constants.DefaultMaxRequestBodyBytes
	}
	defer func() { _ = r.Body.Close() }()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return errReadBody(err)
	}

	if err := validation.ValidateRequestSize(body, maxBytes); err != nil {
		return err
	}
	if len(body) == 0 {
		return errEmptyBody()
	}
	return json.Decode(body, dst)
}

// RequestID extracts the request ID from the X-Request-ID header. When the
// header is absent or empty, a new UUIDv7 is generated. The returned value is
// never empty.
func RequestID(r *http.Request) string {
	if r != nil {
		if id := strings.TrimSpace(r.Header.Get(constants.HeaderRequestID)); id != "" {
			return id
		}
	}
	return uuid.New()
}

// EnsureRequestID returns the request ID to use for the given request and the
// header that should be set on the response. When the X-Request-ID header is
// present and non-empty, that value is used and the returned header is nil.
// Otherwise a new UUIDv7 is generated and the returned header contains the
// X-Request-ID key so the caller can set it on the response.
func EnsureRequestID(r *http.Request) (string, http.Header) {
	if r != nil {
		if id := strings.TrimSpace(r.Header.Get(constants.HeaderRequestID)); id != "" {
			return id, nil
		}
	}
	id := uuid.New()
	h := http.Header{}
	h.Set(constants.HeaderRequestID, id)
	return id, h
}

// ClientIP extracts the client IP address from the request. It first inspects
// the X-Forwarded-For header and returns the first (leftmost) address when
// present. Otherwise it falls back to the request's RemoteAddr, stripping any
// port. When neither yields an address, an empty string is returned.
func ClientIP(r *http.Request) string {
	if r != nil {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			if idx := strings.IndexByte(xff, ','); idx >= 0 {
				return strings.TrimSpace(xff[:idx])
			}
			return strings.TrimSpace(xff)
		}
		if r.RemoteAddr != "" {
			return stripPort(r.RemoteAddr)
		}
	}
	return ""
}

// PathParam extracts a named path parameter from the request. It first checks
// r.PathValue (available in Go 1.22+ net/http ServeMux), then falls back to a
// context-attached params map set via WithParams. When the parameter is not
// found, an empty string is returned.
func PathParam(r *http.Request, name string) string {
	if r == nil {
		return ""
	}
	if v := r.PathValue(name); v != "" {
		return v
	}
	return pathParamFromContext(r, name)
}

// stripPort removes the port from an address of the form "host:port" or
// "[host]:port", returning only the host portion. For addresses without a
// port, the input is returned unchanged.
func stripPort(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}
