// Package httpserver provides an HTTP server builder and a thin router wrapper
// around net/http ServeMux for Project-T services. The server supports
// context-driven graceful shutdown and sensible defaults derived from the
// constants package.
//
// Architecture: this is a Layer 2 package that depends on the standard library
// and the internal constants package. It must not import any higher-layer
// package.
package httpserver
