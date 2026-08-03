package version

import (
	"fmt"
	"runtime"
)

// Build-time variables injected via -ldflags. These are the documented
// exception to the no-global-mutable-state rule.
var (
	buildVersion   = "dev"
	buildCommit    = "unknown"
	buildTime      = "unknown"
	buildGoVersion = "unknown"
	buildService   = ""
)

// BuildInfo holds the build-time metadata for a service binary.
type BuildInfo struct {
	// Version is the semantic version of the build.
	Version string
	// Commit is the VCS commit hash the build was created from.
	Commit string
	// BuildTime is the timestamp the build was produced (RFC3339).
	BuildTime string
	// GoVersion is the Go toolchain version used to build the binary.
	GoVersion string
	// Service is the service slug this binary belongs to.
	Service string
}

// Get returns a BuildInfo snapshot populated from the build-time variables.
// When the variables have not been overridden via -ldflags, the defaults
// ("dev", "unknown", "unknown", "unknown", "") are returned.
func Get() BuildInfo {
	goVersion := buildGoVersion
	if goVersion == "unknown" {
		goVersion = runtime.Version()
	}
	return BuildInfo{
		Version:   buildVersion,
		Commit:    buildCommit,
		BuildTime: buildTime,
		GoVersion: goVersion,
		Service:   buildService,
	}
}

// String returns a human-readable, single-line representation of the build
// information suitable for logging or a /version endpoint.
func (b BuildInfo) String() string {
	return fmt.Sprintf(
		"%s version=%s commit=%s built=%s go=%s",
		serviceOrUnnamed(b.Service),
		b.Version,
		b.Commit,
		b.BuildTime,
		b.GoVersion,
	)
}

// serviceOrUnnamed returns the service slug or "unnamed" when empty.
func serviceOrUnnamed(service string) string {
	if service == "" {
		return "unnamed"
	}
	return service
}
