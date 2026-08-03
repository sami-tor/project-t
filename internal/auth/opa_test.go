package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultDenyOPAClient(t *testing.T) {
	t.Parallel()
	c := NewDefaultDenyOPAClient()
	allowed, err := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "ioc:read",
		Resource:  "/api/v1/iocs",
	})
	if err != nil {
		t.Fatalf("IsAllowed() error = %v", err)
	}
	if allowed {
		t.Fatal("DefaultDenyOPAClient IsAllowed() = true, want false (default deny)")
	}
}

func TestAllowAllOPAClient(t *testing.T) {
	t.Parallel()
	c := NewAllowAllOPAClient()
	allowed, err := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "ioc:read",
		Resource:  "/api/v1/iocs",
	})
	if err != nil {
		t.Fatalf("IsAllowed() error = %v", err)
	}
	if !allowed {
		t.Fatal("AllowAllOPAClient IsAllowed() = false, want true")
	}
}

func TestHTTPOPAClientAllow(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		resp := AuthorizationResponse{}
		resp.Result.Allow = true
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)

	c := NewHTTPOPAClient(OPAConfig{URL: srv.URL})
	allowed, err := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "ioc:read",
		Resource:  "/api/v1/iocs",
	})
	if err != nil {
		t.Fatalf("IsAllowed() error = %v", err)
	}
	if !allowed {
		t.Fatal("IsAllowed() = false, want true")
	}
}

func TestHTTPOPAClientDeny(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		resp := AuthorizationResponse{}
		resp.Result.Allow = false
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)

	c := NewHTTPOPAClient(OPAConfig{URL: srv.URL})
	allowed, _ := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "ioc:read",
	})
	if allowed {
		t.Fatal("IsAllowed() = true, want false")
	}
}

func TestHTTPOPAClientUnreachableFailOpenRead(t *testing.T) {
	t.Parallel()
	// Use a non-listening address to simulate OPA being down.
	c := NewHTTPOPAClient(OPAConfig{
		URL:                 "http://127.0.0.1:0",
		FailClosedForWrites: true,
	})
	allowed, _ := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "ioc:read", // read operation
	})
	if !allowed {
		t.Fatal("IsAllowed() = false for read when OPA down, want true (fail-open)")
	}
}

func TestHTTPOPAClientUnreachableFailClosedWrite(t *testing.T) {
	t.Parallel()
	c := NewHTTPOPAClient(OPAConfig{
		URL:                 "http://127.0.0.1:0",
		FailClosedForWrites: true,
	})
	allowed, _ := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "provider:manage", // write operation
	})
	if allowed {
		t.Fatal("IsAllowed() = true for write when OPA down, want false (fail-closed)")
	}
}

func TestHTTPOPAClientUnreachableFailOpenWrite(t *testing.T) {
	t.Parallel()
	c := NewHTTPOPAClient(OPAConfig{
		URL:                 "http://127.0.0.1:0",
		FailClosedForWrites: false,
	})
	allowed, _ := c.IsAllowed(context.Background(), AuthorizationInput{
		Principal: &Principal{UserID: "user-1"},
		Action:    "provider:manage",
	})
	if !allowed {
		t.Fatal("IsAllowed() = false for write when OPA down and fail-open, want true")
	}
}

func TestIsWriteOperation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		action string
		want   bool
	}{
		{"ioc:read", false},
		{"ioc:enrich", false},
		{"provider:manage", true},
		{"ioc:create", true},
		{"ioc:update", true},
		{"ioc:delete", true},
		{"export", true},
		{"admin", true},
		{"audit:read", false},
	}

	for _, tc := range tests {
		t.Run(tc.action, func(t *testing.T) {
			t.Parallel()
			got := isWriteOperation(tc.action)
			if got != tc.want {
				t.Errorf("isWriteOperation(%q) = %v, want %v", tc.action, got, tc.want)
			}
		})
	}
}
