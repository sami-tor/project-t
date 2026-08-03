// Package response provides helpers for writing JSON HTTP responses in
// Project-T services. It wraps an http.ResponseWriter with convenience
// methods for success, error, and paginated payloads, and offers standalone
// functions for one-off use.
//
// Error responses follow a stable envelope so clients can rely on a consistent
// shape: {"error":{"code":"...","message":"...","details":{...}}}. The
// WriteError function maps internal/errors.Error values to the correct HTTP
// status code automatically.
package response

import (
	"net/http"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/errors"
	"github.com/project-t/projectt/internal/json"
)

// Writer wraps an http.ResponseWriter and provides methods for writing JSON
// responses. It is safe for a single request; do not reuse across requests.
type Writer struct {
	w http.ResponseWriter
}

// NewWriter creates a Writer that writes to the given http.ResponseWriter.
func NewWriter(w http.ResponseWriter) *Writer {
	return &Writer{w: w}
}

// Header returns the header map of the underlying http.ResponseWriter so
// callers can set response headers before writing the body.
func (w *Writer) Header() http.Header {
	return w.w.Header()
}

// JSON writes a JSON response with the given HTTP status code and payload. It
// sets the Content-Type header to application/json; charset=utf-8.
func (w *Writer) JSON(status int, v any) {
	WriteJSON(w.w, status, v)
}

// Error writes a JSON error response with the given status code, error code,
// message, and optional details. It sets the Content-Type header to
// application/json; charset=utf-8.
func (w *Writer) Error(status int, code, message string, details map[string]any) {
	WriteErrorBody(w.w, status, code, message, details)
}

// NoContent writes an empty response with the given HTTP status code. It does
// not set a Content-Type header.
func (w *Writer) NoContent(status int) {
	w.w.WriteHeader(status)
}

// WriteJSON writes a JSON response with the given HTTP status code and payload
// to the provided http.ResponseWriter. It sets the Content-Type header to
// application/json; charset=utf-8. If encoding fails it writes a 500 status
// with a plain-text message.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Encode(v)
	if err != nil {
		writeJSONEncodeError(w, err)
		return
	}
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeJSONUTF8)
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// errorBody is the JSON envelope for error responses.
type errorBody struct {
	Error errorFields `json:"error"`
}

// errorFields carries the code, message, and details of an error response.
type errorFields struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// WriteErrorBody writes a JSON error response with the given status code,
// error code, message, and optional details. It sets the Content-Type header
// to application/json; charset=utf-8.
func WriteErrorBody(w http.ResponseWriter, status int, code, message string, details map[string]any) {
	body := errorBody{
		Error: errorFields{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
	encoded, err := json.Encode(body)
	if err != nil {
		writeJSONEncodeError(w, err)
		return
	}
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeJSONUTF8)
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}

// WriteError maps an error to an HTTP status code and writes a JSON error
// response. When err is (or wraps) an *errors.Error, the error's code and
// message are used and the HTTP status is derived from the code. For any other
// non-nil error, a 500 status with the "internal" code is written. A nil error
// results in a 500 with the "internal" code and a generic message.
func WriteError(w http.ResponseWriter, err error) {
	if err == nil {
		WriteErrorBody(w, http.StatusInternalServerError, string(errors.CodeInternal), "internal server error", nil)
		return
	}
	if e, ok := errors.AsError(err); ok {
		status := errors.HTTPStatus(e.Code)
		WriteErrorBody(w, status, string(e.Code), e.Message, e.Details)
		return
	}
	WriteErrorBody(w, http.StatusInternalServerError, string(errors.CodeInternal), err.Error(), nil)
}

// Pagination holds metadata about a paginated collection of results.
type Pagination struct {
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

// ToMap converts the Pagination to a map suitable for inclusion in a JSON
// response.
func (p Pagination) ToMap() map[string]any {
	return map[string]any{
		"total":       p.Total,
		"page":        p.Page,
		"page_size":   p.PageSize,
		"total_pages": p.TotalPages,
	}
}

// paginatedBody is the JSON envelope for paginated responses.
type paginatedBody struct {
	Data       any            `json:"data"`
	Pagination map[string]any `json:"pagination"`
}

// WritePaginated writes a JSON response with the given status code, data
// payload, and pagination metadata. It sets the Content-Type header to
// application/json; charset=utf-8.
func WritePaginated(w http.ResponseWriter, status int, data any, pagination Pagination) {
	body := paginatedBody{
		Data:       data,
		Pagination: pagination.ToMap(),
	}
	WriteJSON(w, status, body)
}

// writeJSONEncodeError handles a JSON encoding failure by writing a 500
// response with a plain-text message. This is a last resort when the normal
// error envelope itself cannot be encoded.
func writeJSONEncodeError(w http.ResponseWriter, _ error) {
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeText)
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte("internal server error: failed to encode response"))
}
