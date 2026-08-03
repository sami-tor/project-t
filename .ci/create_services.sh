#!/usr/bin/env bash
# Create the 7 Go data-plane services with a consistent, production-quality
# Phase 1 skeleton: real /healthz, /readyz, /version, slog JSON logging,
# graceful shutdown, 12-factor config via env. Self-contained per service
# (shared internal/ libs arrive in Phase 2 — noted as debt).
set -euo pipefail

REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"
SERVICES_DIR="$REPO_ROOT/services"
MODULE="github.com/project-t/projectt"

SERVICES=(
  "gateway:API Gateway — TLS termination, authN/authZ, rate limiting, routing"
  "coordinator:Enrichment Coordinator — sync/async/stream dispatch, in-flight dedup"
  "search:Search & Graph API — OpenSearch + AGE traversal, pivoting"
  "admin:Admin & Jobs API — provider/agent/policy CRUD, bulk jobs, exports"
  "worker:Enrichment Workers — provider fan-out, normalization, scoring, correlation"
  "ai-gateway:AI Gateway — gRPC boundary to the Python AI layer"
  "scheduler:Scheduler — cron jobs and periodic tasks"
)

mkdir -p "$SERVICES_DIR"

for entry in "${SERVICES[@]}"; do
  name="${entry%%:*}"
  desc="${entry#*:}"
  svc_dir="$SERVICES_DIR/$name"
  mkdir -p "$svc_dir"

  # go.mod
  cat > "$svc_dir/go.mod" <<EOF
module ${MODULE}/services/${name}

go 1.22

require (
	${MODULE}/api/go v0.0.0
	google.golang.org/protobuf v1.36.6
)

replace ${MODULE}/api/go => ../../api/go
EOF

  # main.go — real, production-quality Phase 1 skeleton.
  cat > "$svc_dir/main.go" <<'GOEOF'
// Package main is the entrypoint for the service.
//
// Phase 1: a real, production-quality skeleton exposing /healthz, /readyz,
// and /version with structured JSON logging (slog) and graceful shutdown.
// Business logic lands in later phases per docs/04-detailed-component-architecture.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// config holds 12-factor configuration read from the environment.
type config struct {
	httpAddr string
	logLevel slog.Level
}

func loadConfig() config {
	c := config{
		httpAddr: envOr("HTTP_ADDR", ":8080"),
	}
	switch envOr("LOG_LEVEL", "INFO") {
	case "DEBUG":
		c.logLevel = slog.LevelDebug
	case "WARN":
		c.logLevel = slog.LevelWarn
	case "ERROR":
		c.logLevel = slog.LevelError
	default:
		c.logLevel = slog.LevelInfo
	}
	return c
}

func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// buildInfo is populated at build time via -ldflags.
type buildInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
	GoVersion string `json:"go_version"`
}

var (
	buildVersion   = "dev"
	buildCommit    = "unknown"
	buildTime      = "unknown"
	buildGoVersion = "unknown"
)

func newLogger(level slog.Level) *slog.Logger {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(h).With("service", serviceName())
}

func serviceName() string {
	return "projectt-" + serviceSlug()
}

// serviceSlug is overridden per-service via a -ldflags-injected value.
var serviceSlugValue = "service"

func serviceSlug() string {
	return serviceSlugValue
}

type healthResp struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func healthHandler(logger *slog.Logger, serving bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := "SERVING"
		if !serving {
			status = "NOT_SERVING"
		}
		logger.Debug("health check", "path", r.URL.Path, "status", status)
		writeJSON(w, http.StatusOK, healthResp{Status: status})
	}
}

func versionHandler(bi buildInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, bi)
	}
}

func run(ctx context.Context, cfg config, bi buildInfo) error {
	logger := newLogger(cfg.logLevel)
	mux := http.NewServeMux()

	// Phase 1 readiness is true once the server is up. Phase 2+ will gate on
	// critical downstreams (DB/Redis/NATS) per docs/13-security-architecture.md
	// §13.10.
	mux.HandleFunc("/healthz", healthHandler(logger, true))
	mux.HandleFunc("/readyz", healthHandler(logger, true))
	mux.HandleFunc("/version", versionHandler(bi))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": serviceName(),
			"status":  "ok",
			"phase":   "1",
		})
	})

	srv := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting", "addr", cfg.httpAddr, "version", bi.Version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown initiated")
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		return err
	}
	logger.Info("stopped")
	return nil
}

func main() {
	addrFlag := flag.String("addr", "", "override HTTP_ADDR")
	flag.Parse()

	cfg := loadConfig()
	if *addrFlag != "" {
		cfg.httpAddr = *addrFlag
	}

	bi := buildInfo{
		Version:   buildVersion,
		Commit:    buildCommit,
		BuildTime: buildTime,
		GoVersion: buildGoVersion,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cfg, bi); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("fatal", "service", serviceName(), "error", err)
		os.Exit(1)
	}
}
GOEOF

  # Inject the service slug via a sentinel file so the build can -ldflags it.
  cat > "$svc_dir/slug.go" <<EOF
//go:build ignore
// This file exists only to document the ldflags injection point. The actual
// value is injected at build time via:
//   go build -ldflags "-X main.serviceSlugValue=${name}" ./services/${name}
package main
EOF
  rm "$svc_dir/slug.go"

  # README.md
  cat > "$svc_dir/README.md" <<EOF
# \`services/${name}\` — ${desc}

Go service in the Project-T data plane. See
[\`docs/04-detailed-component-architecture.md\`](../../docs/04-detailed-component-architecture.md)
for the full service specification.

## Phase 1 status

Real skeleton: \`/healthz\`, \`/readyz\`, \`/version\`, structured JSON logging
(\`slog\`), 12-factor config via env, graceful shutdown. Business logic lands
in later phases.

## Build & run

\`\`\`bash
# from repo root (WSL2)
go build -ldflags "-X main.serviceSlugValue=${name} -X main.buildVersion=0.1.0" ./services/${name}
./${name}
\`\`\`

Or via the workspace:

\`\`\`bash
go build ./services/${name}
\`\`\`

## Configuration (env)

| Var | Default | Description |
|---|---|---|
| \`HTTP_ADDR\` | \`:8080\` | HTTP listen address |
| \`LOG_LEVEL\` | \`INFO\` | One of \`DEBUG\`, \`INFO\`, \`WARN\`, \`ERROR\` |

## Endpoints

| Path | Description |
|---|---|
| \`GET /healthz\` | Liveness (always 200 in Phase 1) |
| \`GET /readyz\` | Readiness (always 200 in Phase 1; gated on downstreams from Phase 2) |
| \`GET /version\` | Build provenance |
EOF

  echo "created services/${name}"
done

# services/README.md
cat > "$SERVICES_DIR/README.md" <<'EOF'
# `services/` — Go data plane + TypeScript BFF

Each subdirectory is an independently deployable service. See
[`docs/04-detailed-component-architecture.md`](../docs/04-detailed-component-architecture.md)
for the per-service specification.

## Go services

| Service | Responsibility | Doc ref |
|---|---|---|
| `gateway` | API gateway: TLS, authN/authZ, rate limit, routing | §4.2 |
| `coordinator` | Enrichment coordinator: sync/async/stream, dedup | §4.3 |
| `search` | Search & Graph API: OpenSearch + AGE traversal | §4.4 |
| `admin` | Admin & Jobs API: CRUD, bulk jobs, exports | §4.5 |
| `worker` | Enrichment workers: provider fan-out, normalize, score, correlate | §4.6 |
| `ai-gateway` | AI gRPC boundary to the Python AI layer | §4.10 |
| `scheduler` | Cron scheduler | §4.11 |

The Go workspace (`go.work` at repo root) aggregates all Go modules: `api/go`
and every service under `services/`.

## TypeScript BFF

| Service | Responsibility |
|---|---|
| `bff` | Backend-for-frontend (Hono); aggregates gateway calls + WebSocket/SSE |

## Build

```bash
# from repo root
go work sync
go build ./...
go test ./...
golangci-lint run
```
EOF

echo ">>> services created"
