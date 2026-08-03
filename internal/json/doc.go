// Package json wraps encoding/json with consistent configuration for
// all Project-T services.
//
// HTML escaping is disabled (via json.Encoder.SetEscapeHTML(false)) so
// that characters like <, >, and & are preserved in JSON output rather
// than being escaped to \u003c, \u003e, and \u0026. Output is compact
// (no indentation or trailing newline).
//
// Architecture: this is a Layer 0 leaf package that depends only on the
// standard library. It must not import any other internal package.
package json
