// Package middleware provides composable HTTP middleware for Project-T
// services: request logging, panic recovery, request ID propagation, CORS,
// security headers, and Prometheus metrics.
//
// Middleware is expressed as a function that wraps an http.Handler. The Chain
// function composes multiple middlewares so that the first middleware in the
// list is the outermost wrapper (executed first on the request path).
//
// Architecture: this is a Layer 2 package that depends on the standard library,
// the internal context, constants, metrics, security, and uuid packages. It
// must not import any higher-layer package.
package middleware
