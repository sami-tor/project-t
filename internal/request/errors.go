package request

import (
	"context"
	"errors"
	"net/http"
)

// errNilRequestError is returned when a nil *http.Request is passed to
// ParseJSONBody.
type errNilRequestError struct{}

func (errNilRequestError) Error() string { return "request: nil request" }

// errEmptyBodyError is returned when the request body is empty.
type errEmptyBodyError struct{}

func (errEmptyBodyError) Error() string { return "request: empty body" }

// errReadBodyError wraps an error encountered while reading the request body.
type errReadBodyError struct {
	cause error
}

func (e *errReadBodyError) Error() string {
	return "request: failed to read body: " + e.cause.Error()
}

func (e *errReadBodyError) Unwrap() error { return e.cause }

// errNilRequest returns the sentinel error for a nil request.
func errNilRequest() error { return errNilRequestError{} }

// errEmptyBody returns the sentinel error for an empty body.
func errEmptyBody() error { return errEmptyBodyError{} }

// errReadBody wraps a read error.
func errReadBody(cause error) error {
	return &errReadBodyError{cause: cause}
}

// paramsKey is an unexported context key type used for storing path parameter
// maps in a request context. This enables PathParam to work with routers that
// do not use the standard library ServeMux (e.g. chi) when the caller attaches
// the params via WithParams.
type paramsKey struct{}

// pathParamFromContext attempts to extract a path parameter from the request
// context using a params map attached via WithParams. It returns an empty
// string when no params map is present.
func pathParamFromContext(r *http.Request, name string) string {
	v := r.Context().Value(paramsKey{})
	if v == nil {
		return ""
	}
	params, ok := v.(map[string]string)
	if !ok {
		return ""
	}
	return params[name]
}

// WithParams attaches a path parameter map to the context so that PathParam
// can extract values from it. This is useful with routers that store path
// parameters in the context (e.g. chi) and in tests.
func WithParams(ctx context.Context, params map[string]string) context.Context {
	return context.WithValue(ctx, paramsKey{}, params)
}

// Compile-time interface checks.
var (
	_ error = errNilRequestError{}
	_ error = errEmptyBodyError{}
	_ error = (*errReadBodyError)(nil)
)

// ErrNilRequest is returned by ParseJSONBody when the request is nil.
var ErrNilRequest = errNilRequestError{}

// ErrEmptyBody is returned by ParseJSONBody when the body is empty.
var ErrEmptyBody = errEmptyBodyError{}

// IsNilRequestError reports whether err is the sentinel nil-request error.
func IsNilRequestError(err error) bool {
	var e errNilRequestError
	return errors.As(err, &e)
}

// IsEmptyBodyError reports whether err is the sentinel empty-body error.
func IsEmptyBodyError(err error) bool {
	var e errEmptyBodyError
	return errors.As(err, &e)
}
