package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	libctx "github.com/project-t/projectt/internal/context"
)

func TestAuthenticationMiddlewareSuccess(t *testing.T) {
	t.Parallel()

	authn := NewAPIKeyAuthenticator()
	authn.AddKey("test-key", &Principal{UserID: "user-1", TenantID: "tenant-1"})

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := PrincipalFromContext(r.Context())
		if p == nil {
			t.Fatal("principal not in context")
		}
		if p.UserID != "user-1" {
			t.Errorf("UserID = %q, want %q", p.UserID, "user-1")
		}
		called = true
		w.WriteHeader(http.StatusOK)
	})

	mw := Authentication(authn)
	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set("X-API-Key", "test-key")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Fatal("next handler was not called")
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestAuthenticationMiddlewareFailure(t *testing.T) {
	t.Parallel()

	authn := NewAPIKeyAuthenticator()

	called := false
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		called = true
	})

	mw := Authentication(authn)
	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if called {
		t.Fatal("next handler was called despite auth failure")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthenticationWithAuditSuccess(t *testing.T) {
	t.Parallel()

	authn := NewAPIKeyAuthenticator()
	authn.AddKey("test-key", &Principal{UserID: "user-1", TenantID: "tenant-1"})
	auditLogger := NewInMemoryAuditLogger()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := AuthenticationWithAudit(authn, auditLogger)
	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set("X-API-Key", "test-key")
	// Add request ID to context for audit correlation.
	ctx := libctx.WithRequestID(req.Context(), "req-123")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if auditLogger.Size() != 1 {
		t.Fatalf("audit log size = %d, want 1", auditLogger.Size())
	}
	events := auditLogger.Events()
	if events[0].Type != AuditAuthSuccess {
		t.Errorf("event type = %q, want %q", events[0].Type, AuditAuthSuccess)
	}
	if events[0].Actor != "user-1" {
		t.Errorf("event actor = %q, want %q", events[0].Actor, "user-1")
	}
}

func TestAuthenticationWithAuditFailure(t *testing.T) {
	t.Parallel()

	authn := NewAPIKeyAuthenticator()
	auditLogger := NewInMemoryAuditLogger()

	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("next handler should not be called")
	})

	mw := AuthenticationWithAudit(authn, auditLogger)
	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if auditLogger.Size() != 1 {
		t.Fatalf("audit log size = %d, want 1", auditLogger.Size())
	}
	events := auditLogger.Events()
	if events[0].Type != AuditAuthFailure {
		t.Errorf("event type = %q, want %q", events[0].Type, AuditAuthFailure)
	}
}

func TestAuthorizationMiddlewareAllow(t *testing.T) {
	t.Parallel()

	opa := NewAllowAllOPAClient()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := Authorization(opa, "ioc:read")
	handler := mw(next)

	// Need a principal in context.
	p := &Principal{UserID: "user-1"}
	ctx := ContextWithPrincipal(context.Background(), p)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/iocs", http.NoBody)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestAuthorizationMiddlewareDeny(t *testing.T) {
	t.Parallel()

	opa := NewDefaultDenyOPAClient()

	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("next handler should not be called when denied")
	})

	mw := Authorization(opa, "ioc:read")
	handler := mw(next)

	p := &Principal{UserID: "user-1"}
	ctx := ContextWithPrincipal(context.Background(), p)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/iocs", http.NoBody)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestAuthorizationMiddlewareNoPrincipal(t *testing.T) {
	t.Parallel()

	opa := NewAllowAllOPAClient()

	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("next handler should not be called without principal")
	})

	mw := Authorization(opa, "ioc:read")
	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRequirePermissionMiddleware(t *testing.T) {
	t.Parallel()

	t.Run("has permission", func(t *testing.T) {
		t.Parallel()
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		mw := RequirePermission("ioc:read")
		handler := mw(next)

		p := &Principal{Permissions: []string{"ioc:read"}}
		ctx := ContextWithPrincipal(context.Background(), p)

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("missing permission", func(t *testing.T) {
		t.Parallel()
		next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			t.Fatal("next handler should not be called")
		})

		mw := RequirePermission("ioc:enrich")
		handler := mw(next)

		p := &Principal{Permissions: []string{"ioc:read"}}
		ctx := ContextWithPrincipal(context.Background(), p)

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})

	t.Run("admin wildcard", func(t *testing.T) {
		t.Parallel()
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		mw := RequirePermission("ioc:enrich")
		handler := mw(next)

		p := &Principal{Permissions: []string{"admin:*"}}
		ctx := ContextWithPrincipal(context.Background(), p)

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d (admin wildcard)", rec.Code, http.StatusOK)
		}
	})

	t.Run("no principal", func(t *testing.T) {
		t.Parallel()
		next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

		mw := RequirePermission("ioc:read")
		handler := mw(next)

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}

func TestRequirePermissionWithModel(t *testing.T) {
	t.Parallel()
	model := DefaultRBACModel()

	t.Run("role-based permission", func(t *testing.T) {
		t.Parallel()
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		mw := RequirePermissionWithModel(model, "ioc:read")
		handler := mw(next)

		p := &Principal{Roles: []string{"analyst"}}
		ctx := ContextWithPrincipal(context.Background(), p)

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("missing role permission", func(t *testing.T) {
		t.Parallel()
		next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

		mw := RequirePermissionWithModel(model, "provider:manage")
		handler := mw(next)

		p := &Principal{Roles: []string{"analyst"}}
		ctx := ContextWithPrincipal(context.Background(), p)

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
	})
}

func TestEnsurePrincipal(t *testing.T) {
	t.Parallel()

	t.Run("with principal", func(t *testing.T) {
		t.Parallel()
		p := &Principal{UserID: "user-1"}
		ctx := ContextWithPrincipal(context.Background(), p)
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()

		got, ok := EnsurePrincipal(rec, req)
		if !ok {
			t.Fatal("EnsurePrincipal() ok = false, want true")
		}
		if got.UserID != "user-1" {
			t.Errorf("UserID = %q, want %q", got.UserID, "user-1")
		}
	})

	t.Run("without principal", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		rec := httptest.NewRecorder()

		_, ok := EnsurePrincipal(rec, req)
		if ok {
			t.Fatal("EnsurePrincipal() ok = true, want false")
		}
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}
