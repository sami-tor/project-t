// Package errors defines a typed error system used across Project-T services.
//
// It provides an Error type that carries a stable ErrorCode, a human-readable
// message, structured details, and an optional wrapped cause. Error codes map
// deterministically to HTTP status codes so that transport layers can convert
// errors without inspecting messages.
//
// Architecture: this is a Layer 0 leaf package that depends only on the
// standard library. It must not import any other internal package.
package errors

import (
	"errors"
	"fmt"
)

// ErrorCode is a stable, machine-readable identifier for a failure category.
// It is independent of transport and may be surfaced to clients.
type ErrorCode string

// Well-known error codes. Add new codes here rather than inventing ad-hoc
// strings at call sites.
const (
	CodeInvalidInput       ErrorCode = "invalid_input"
	CodeNotFound           ErrorCode = "not_found"
	CodeUnauthorized       ErrorCode = "unauthorized"
	CodeForbidden          ErrorCode = "forbidden"
	CodeConflict           ErrorCode = "conflict"
	CodeRateLimited        ErrorCode = "rate_limited"
	CodeInternal           ErrorCode = "internal"
	CodeServiceUnavailable ErrorCode = "service_unavailable"
	CodeTimeout            ErrorCode = "timeout"
	CodeCircuitOpen        ErrorCode = "circuit_open"
	CodeProviderError      ErrorCode = "provider_error"
	CodeValidationFailed   ErrorCode = "validation_failed"
)

// Error is a typed error carrying a code, message, optional structured
// details, and an optional wrapped cause.
type Error struct {
	Code    ErrorCode
	Message string
	Details map[string]any
	Cause   error
}

// New creates an Error with the given code and message and no wrapped cause.
func New(code ErrorCode, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// Wrap creates an Error with the given code, message, and wrapped cause.
func Wrap(code ErrorCode, message string, cause error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// Error returns a formatted error string. When the Error wraps a cause the
// format is "code: message: cause"; otherwise it is "code: message".
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %s", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the wrapped cause, enabling errors.Is and errors.As to
// traverse the error chain.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// HTTPStatus maps an ErrorCode to the HTTP status code that best represents it
// to a client. Unknown codes default to 500 (internal server error).
func HTTPStatus(code ErrorCode) int {
	switch code {
	case CodeInvalidInput:
		return 400
	case CodeNotFound:
		return 404
	case CodeUnauthorized:
		return 401
	case CodeForbidden:
		return 403
	case CodeConflict:
		return 409
	case CodeRateLimited:
		return 429
	case CodeInternal:
		return 500
	case CodeServiceUnavailable:
		return 503
	case CodeTimeout:
		return 504
	case CodeCircuitOpen:
		return 503
	case CodeProviderError:
		return 502
	case CodeValidationFailed:
		return 422
	default:
		return 500
	}
}

// IsCode reports whether err is an *Error whose code matches the given code.
// It returns false for nil errors and for errors that are not *Error.
func IsCode(err error, code ErrorCode) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Code == code
}

// AsError attempts to extract an *Error from err. It returns the *Error and
// true when err is (or wraps) an *Error; otherwise it returns nil and false.
func AsError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}
