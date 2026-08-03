// Package version exposes build-time metadata for Project-T services.
//
// Build-time variables (buildVersion, buildCommit, buildTime, buildGoVersion,
// buildService) are injected via -ldflags and are the only documented source
// of global mutable state in this package. Get returns a snapshot of the
// current build information.
//
// Architecture: this is a Layer 0 leaf package with no internal dependencies.
// It must not import any other internal package.
package version
