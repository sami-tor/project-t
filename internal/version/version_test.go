package version

import (
	"runtime"
	"strings"
	"testing"
)

func TestGetDefaults(t *testing.T) {
	info := Get()
	if info.Version != "dev" {
		t.Fatalf("Version = %q, want %q", info.Version, "dev")
	}
	if info.Commit != "unknown" {
		t.Fatalf("Commit = %q, want %q", info.Commit, "unknown")
	}
	if info.BuildTime != "unknown" {
		t.Fatalf("BuildTime = %q, want %q", info.BuildTime, "unknown")
	}
	if info.Service != "" {
		t.Fatalf("Service = %q, want empty", info.Service)
	}
	// buildGoVersion defaults to "unknown" and Get substitutes runtime.Version().
	if info.GoVersion != runtime.Version() {
		t.Fatalf("GoVersion = %q, want %q", info.GoVersion, runtime.Version())
	}
}

func TestGetWithExplicitGoVersion(t *testing.T) {
	saved := buildGoVersion
	t.Cleanup(func() { buildGoVersion = saved })
	buildGoVersion = "go1.22.0"

	info := Get()
	if info.GoVersion != "go1.22.0" {
		t.Fatalf("GoVersion = %q, want %q", info.GoVersion, "go1.22.0")
	}
}

func TestGetWithInjectedValues(t *testing.T) {
	saved := struct {
		version, commit, time, goVersion, service string
	}{
		buildVersion, buildCommit, buildTime, buildGoVersion, buildService,
	}
	t.Cleanup(func() {
		buildVersion = saved.version
		buildCommit = saved.commit
		buildTime = saved.time
		buildGoVersion = saved.goVersion
		buildService = saved.service
	})

	buildVersion = "1.2.3"
	buildCommit = "abcdef123456"
	buildTime = "2024-01-02T03:04:05Z"
	buildGoVersion = "go1.22.0"
	buildService = "gateway"

	info := Get()
	if info.Version != "1.2.3" {
		t.Fatalf("Version = %q, want %q", info.Version, "1.2.3")
	}
	if info.Commit != "abcdef123456" {
		t.Fatalf("Commit = %q, want %q", info.Commit, "abcdef123456")
	}
	if info.BuildTime != "2024-01-02T03:04:05Z" {
		t.Fatalf("BuildTime = %q, want %q", info.BuildTime, "2024-01-02T03:04:05Z")
	}
	if info.GoVersion != "go1.22.0" {
		t.Fatalf("GoVersion = %q, want %q", info.GoVersion, "go1.22.0")
	}
	if info.Service != "gateway" {
		t.Fatalf("Service = %q, want %q", info.Service, "gateway")
	}
}

func TestStringFormat(t *testing.T) {
	info := BuildInfo{
		Version:   "1.2.3",
		Commit:    "abcdef",
		BuildTime: "2024-01-02T03:04:05Z",
		GoVersion: "go1.22.0",
		Service:   "gateway",
	}
	got := info.String()
	want := "gateway version=1.2.3 commit=abcdef built=2024-01-02T03:04:05Z go=go1.22.0"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestStringUnnamedService(t *testing.T) {
	info := BuildInfo{
		Version:   "dev",
		Commit:    "unknown",
		BuildTime: "unknown",
		GoVersion: "go1.22.0",
		Service:   "",
	}
	got := info.String()
	if !strings.HasPrefix(got, "unnamed ") {
		t.Fatalf("String() = %q, want prefix %q", got, "unnamed ")
	}
}

func TestStringContainsAllFields(t *testing.T) {
	info := BuildInfo{
		Version:   "9.9.9",
		Commit:    "deadbeef",
		BuildTime: "2025-06-07T08:09:10Z",
		GoVersion: "go1.23.0",
		Service:   "coordinator",
	}
	got := info.String()
	for _, sub := range []string{"coordinator", "version=9.9.9", "commit=deadbeef", "built=2025-06-07T08:09:10Z", "go=go1.23.0"} {
		if !strings.Contains(got, sub) {
			t.Fatalf("String() = %q, missing %q", got, sub)
		}
	}
}
