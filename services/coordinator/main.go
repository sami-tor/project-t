// Package main is the entrypoint for the coordinator service.
//
// Phase 2: uses the shared internal/platform package for HTTP server,
// middleware, health checks, metrics, logging, and graceful shutdown.
// Business logic lands in later phases per docs/04-detailed-component-architecture.md.
package main

import (
	"net/http"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/platform"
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

// createHandler builds the HTTP handler for the service. It registers the
// root handler and relies on the platform package to register health checks
// and apply middleware.
func createHandler(svc *platform.Service) http.Handler {
	router := svc.Router()
	svc.RegisterHealthChecks(router)

	router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSON(w, http.StatusOK, map[string]string{
			"service": constants.ServicePrefix + "-" + serviceSlugValue,
			"status":  "ok",
			"phase":   "2",
		})
	})

	return router
}
