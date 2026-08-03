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
