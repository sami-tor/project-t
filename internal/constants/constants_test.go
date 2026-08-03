package constants

import "testing"

func TestServiceNames(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"gateway", ServiceGateway},
		{"coordinator", ServiceCoordinator},
		{"search", ServiceSearch},
		{"admin", ServiceAdmin},
		{"worker", ServiceWorker},
		{"ai-gateway", ServiceAIGateway},
		{"scheduler", ServiceScheduler},
		{"bff", ServiceBFF},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want != tc.name {
				t.Fatalf("got %q, want %q", tc.want, tc.name)
			}
		})
	}
}

func TestServicePrefix(t *testing.T) {
	if ServicePrefix != "projectt" {
		t.Fatalf("ServicePrefix = %q, want %q", ServicePrefix, "projectt")
	}
}

func TestEnvVars(t *testing.T) {
	if EnvHTTPAddr != "HTTP_ADDR" {
		t.Fatalf("EnvHTTPAddr = %q", EnvHTTPAddr)
	}
	if EnvLogLevel != "LOG_LEVEL" {
		t.Fatalf("EnvLogLevel = %q", EnvLogLevel)
	}
}

func TestHeaders(t *testing.T) {
	if HeaderRequestID != "X-Request-ID" {
		t.Fatalf("HeaderRequestID = %q", HeaderRequestID)
	}
	if HeaderContentType != "Content-Type" {
		t.Fatalf("HeaderContentType = %q", HeaderContentType)
	}
}

func TestContentTypes(t *testing.T) {
	if ContentTypeJSON != "application/json" {
		t.Fatalf("ContentTypeJSON = %q", ContentTypeJSON)
	}
}

func TestAPIVersion(t *testing.T) {
	if APIVersionV1 != "v1" {
		t.Fatalf("APIVersionV1 = %q", APIVersionV1)
	}
	if APIPrefix != "/api/v1" {
		t.Fatalf("APIPrefix = %q", APIPrefix)
	}
}

func TestDefaultTimeouts(t *testing.T) {
	if DefaultReadHeaderTimeoutSec != 5 {
		t.Fatalf("DefaultReadHeaderTimeoutSec = %d", DefaultReadHeaderTimeoutSec)
	}
	if DefaultShutdownTimeoutSec != 10 {
		t.Fatalf("DefaultShutdownTimeoutSec = %d", DefaultShutdownTimeoutSec)
	}
}

func TestDefaultPorts(t *testing.T) {
	if DefaultHTTPPort != 8080 {
		t.Fatalf("DefaultHTTPPort = %d", DefaultHTTPPort)
	}
}

func TestSizeLimits(t *testing.T) {
	if DefaultMaxRequestBodyBytes != 1<<20 {
		t.Fatalf("DefaultMaxRequestBodyBytes = %d", DefaultMaxRequestBodyBytes)
	}
	if DefaultMaxBulkBodyBytes != 10<<20 {
		t.Fatalf("DefaultMaxBulkBodyBytes = %d", DefaultMaxBulkBodyBytes)
	}
}

func TestHealthPaths(t *testing.T) {
	if PathHealthz != "/healthz" {
		t.Fatalf("PathHealthz = %q", PathHealthz)
	}
	if PathReadyz != "/readyz" {
		t.Fatalf("PathReadyz = %q", PathReadyz)
	}
	if PathVersion != "/version" {
		t.Fatalf("PathVersion = %q", PathVersion)
	}
}

func TestHealthStatuses(t *testing.T) {
	if HealthStatusServing != "SERVING" {
		t.Fatalf("HealthStatusServing = %q", HealthStatusServing)
	}
	if HealthStatusNotServing != "NOT_SERVING" {
		t.Fatalf("HealthStatusNotServing = %q", HealthStatusNotServing)
	}
	if HealthStatusDegraded != "DEGRADED" {
		t.Fatalf("HealthStatusDegraded = %q", HealthStatusDegraded)
	}
}
