// Package request provides helpers for extracting common values from
// http.Request objects in Project-T services: JSON body parsing, request ID
// extraction and generation, client IP resolution, and path parameter lookup.
//
// It integrates with the internal json, validation, constants, and uuid
// packages so that request handling follows consistent project conventions
// for size limits, header names, and ID formats.
//
// Architecture: this is a Layer 1 package that depends on the standard library
// and the internal constants, json, validation, and uuid packages. It must not
// import any higher-layer package.
package request
