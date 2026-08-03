// Package main is the entrypoint for the gateway service.
//
// The gateway is the public-facing API for Project-T. It exposes REST
// endpoints for IOC enrichment, search, jobs, providers, and health.
// Per docs §12.4, all REST endpoints are under /api/v1/.
package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/enrichment"
	"github.com/project-t/projectt/internal/platform"
	"github.com/project-t/projectt/internal/provider"
	"github.com/project-t/projectt/internal/response"
)

// serviceSlugValue is overridden per-service via a -ldflags-injected value.
var serviceSlugValue = ""

func main() {
	if serviceSlugValue == "" {
		panic("serviceSlugValue must be set via -ldflags -X main.serviceSlugValue=<name>")
	}

	if err := platform.Run(serviceSlugValue, createHandler); err != nil {
		panic(err)
	}
}

// createHandler builds the HTTP handler for the gateway service. It registers
// all REST API endpoints under /api/v1/ and the root endpoint.
func createHandler(svc *platform.Service) http.Handler {
	router := svc.Router()
	svc.RegisterHealthChecks(router)

	// Register the enrichment pipeline with all real providers.
	// Mock provider is available via provider.NewMockProvider() for offline testing.
	registry := provider.NewRegistry()
	_ = registry.Register(provider.NewURLhausProvider())
	_ = registry.Register(provider.NewMalwareBazaarProvider())
	_ = registry.Register(provider.NewThreatFoxProvider())
	_ = registry.Register(provider.NewAbuseIPDBProvider())
	_ = registry.Register(provider.NewOTXProvider())
	_ = registry.Register(provider.NewVirusTotalProvider())
	_ = registry.Register(provider.NewIPinfoProvider())
	_ = registry.Register(provider.NewSpamhausProvider())
	_ = registry.Register(provider.NewPhishTankProvider())
	_ = registry.Register(provider.NewGoogleSafeBrowsingProvider())
	_ = registry.Register(provider.NewCyberCrimeTrackerProvider())
	_ = registry.Register(provider.NewIPAPIProvider())
	_ = registry.Register(provider.NewIPAddressToProvider())
	_ = registry.Register(provider.NewWorldIPProvider())
	_ = registry.Register(provider.NewCertSpotterProvider())
	_ = registry.Register(provider.NewSubdomainCenterProvider())
	_ = registry.Register(provider.NewOpenPhishProvider())
	_ = registry.Register(provider.NewIPBlocklistProvider())
	_ = registry.Register(provider.NewRobtexProvider())

	enrichSvc := enrichment.NewEnrichmentService(registry)

	// Root endpoint — service info.
	router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"service":   constants.ServicePrefix + "-" + serviceSlugValue,
			"status":    "ok",
			"version":   "v1",
			"endpoints": []string{"/api/v1/enrich", "/api/v1/iocs", "/api/v1/iocs/{id}", "/api/v1/providers", "/healthz", "/readyz", "/version"},
		})
	})

	// API v1 routes.
	router.Post("/api/v1/enrich", handleEnrich(enrichSvc))
	router.Get("/api/v1/iocs", handleListIOCs(enrichSvc))
	router.Get("/api/v1/providers", handleListProviders(registry))
	router.Get("/api/v1/providers/{id}", handleGetProvider(registry))
	router.Get("/api/v1/iocs/{id}", handleGetIOC())

	return router
}

// handleEnrich returns a handler that processes IOC enrichment requests.
func handleEnrich(svc *enrichment.EnrichmentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req enrichment.EnrichRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.WriteError(w, err)
			return
		}

		if req.IOCValue == "" {
			response.WriteErrorBody(w, http.StatusBadRequest, "invalid_input", "ioc_value is required", nil)
			return
		}

		result, err := svc.Enrich(r.Context(), req)
		if err != nil {
			response.WriteErrorBody(w, http.StatusBadRequest, "enrichment_failed", err.Error(), nil)
			return
		}

		response.WriteJSON(w, http.StatusOK, result)
	}
}

// handleListProviders returns a handler that lists all registered providers.
func handleListProviders(registry *provider.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		providers := registry.List()
		var items []map[string]any
		for _, p := range providers {
			caps := p.Capabilities()
			items = append(items, map[string]any{
				"id":              caps.ID,
				"version":         caps.Version,
				"supported_types": caps.SupportedTypes,
				"operations":      caps.Operations,
				"rate_limit_rps":  caps.RateLimitRPS,
			})
		}
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"providers": items,
			"count":     len(items),
		})
	}
}

// handleGetProvider returns a handler that gets a single provider by ID.
func handleGetProvider(registry *provider.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		p, err := registry.Get(id)
		if err != nil {
			response.WriteErrorBody(w, http.StatusNotFound, "not_found", "provider not found", nil)
			return
		}
		caps := p.Capabilities()
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"id":              caps.ID,
			"version":         caps.Version,
			"supported_types": caps.SupportedTypes,
			"operations":      caps.Operations,
			"rate_limit_rps":  caps.RateLimitRPS,
		})
	}
}

// handleGetIOC returns a handler that returns a placeholder IOC record.
// In a full implementation, this would query the database.
func handleGetIOC() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"id":       id,
			"message":  "IOC retrieval from database is not yet wired",
			"endpoint": "/api/v1/iocs/{id}",
		})
	}
}

// handleListIOCs returns a handler that lists recent enrichment results.
func handleListIOCs(svc *enrichment.EnrichmentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 100
		if q := r.URL.Query().Get("limit"); q != "" {
			if n, err := strconv.Atoi(q); err == nil && n > 0 {
				limit = n
			}
		}
		items := svc.Recent(limit)
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"items": items,
			"count": len(items),
		})
	}
}
