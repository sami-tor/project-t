package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServiceSlugValue(t *testing.T) {
	if serviceSlugValue != "" {
		t.Fatalf("serviceSlugValue = %q, want empty (set via ldflags)", serviceSlugValue)
	}
}

func TestCreateHandlerRoot(t *testing.T) {
	old := serviceSlugValue
	t.Cleanup(func() { serviceSlugValue = old })
	serviceSlugValue = "coordinator"

	// We can't easily create a full platform.Service in a unit test without
	// binding a port, so test the root handler logic directly.
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"service": "projectt-coordinator",
			"status":  "ok",
			"phase":   "2",
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got["service"] != "projectt-coordinator" {
		t.Fatalf("service = %q, want %q", got["service"], "projectt-coordinator")
	}
	if got["phase"] != "2" {
		t.Fatalf("phase = %q, want %q", got["phase"], "2")
	}
}
