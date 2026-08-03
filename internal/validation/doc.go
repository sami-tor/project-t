// Package validation provides pure validators for indicator-of-compromise
// (IOC) values and related request inputs used across the Project-T platform.
//
// Validators are dispatched by ValidateIOC based on a types.IOCType and cover
// IPv4, IPv6, domain, URL, email, and file-hash indicators. Additional helpers
// validate request body sizes and bounded string lengths.
//
// All functions are pure, allocation-light where practical, and free of global
// mutable state. They depend only on the Go standard library and the
// internal/types package.
//
// Architecture: this is a Layer 0 utility package. It may import
// internal/types but must not import any service-level package.
package validation
