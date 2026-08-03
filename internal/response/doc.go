// Package response provides helpers for writing JSON HTTP responses in
// Project-T services. It wraps an http.ResponseWriter with convenience
// methods for success, error, and paginated payloads, and offers standalone
// functions for one-off use.
//
// Error responses follow a stable envelope so clients can rely on a consistent
// shape: {"error":{"code":"...","message":"...","details":{...}}}. The
// WriteError function maps internal/errors.Error values to the correct HTTP
// status code automatically.
//
// Architecture: this is a Layer 1 package that depends on the standard library
// and the internal constants, errors, and json packages. It must not import
// any higher-layer package.
package response
