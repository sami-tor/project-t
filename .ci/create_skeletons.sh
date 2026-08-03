#!/usr/bin/env bash
set -euo pipefail
REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"

# --- infra/ ---
mkdir -p "$REPO_ROOT/infra/docker" "$REPO_ROOT/infra/helm" "$REPO_ROOT/infra/k8s" "$REPO_ROOT/infra/terraform" "$REPO_ROOT/infra/sbom" "$REPO_ROOT/infra/observability" "$REPO_ROOT/infra/scripts"

cat > "$REPO_ROOT/infra/README.md" <<'EOF'
# `infra/` — Infrastructure & DevSecOps

Holds all infrastructure-as-code, container definitions, Helm charts, Kubernetes manifests,
Terraform, observability config, SBOM outputs, and infra scripts. See
[`docs/15-observability.md`](../docs/15-observability.md),
[`docs/16-deployment-architecture.md`](../docs/16-deployment-architecture.md), and
[`docs/17-repository-structure.md`](../docs/17-repository-structure.md) §17.2.6.

## Phase 1 status

Skeleton directories with READMEs only. Docker, Helm, Terraform, and observability configs
land in Phase 15–16.

## Layout

```
infra/
├── docker/           # Dockerfiles per service (Phase 15)
├── helm/             # Helm charts (Phase 15)
├── k8s/              # raw Kubernetes manifests (Phase 15)
├── terraform/        # IaC for cloud resources (Phase 16)
├── sbom/             # generated SBOM artifacts (gitignored)
├── observability/    # Prometheus rules, Grafana dashboards, OTel config (Phase 14)
└── scripts/          # infra helper scripts
```
EOF

cat > "$REPO_ROOT/infra/docker/README.md" <<'EOF'
# `infra/docker/` — Container images

Dockerfiles for each Project-T service. Images are built with `ko` (Go) or `buildkit` (Python/Rust/TS),
signed with `cosign`, and have SBOMs attached. See `docs/16-deployment-architecture.md`.

**Phase 1:** empty — Dockerfiles land in Phase 15.
EOF

cat > "$REPO_ROOT/infra/helm/README.md" <<'EOF'
# `infra/helm/` — Helm charts

Helm charts for deploying Project-T to Kubernetes. Includes an umbrella chart and per-service
subcharts. See `docs/16-deployment-architecture.md`.

**Phase 1:** empty — charts land in Phase 15.
EOF

cat > "$REPO_ROOT/infra/k8s/README.md" <<'EOF'
# `infra/k8s/` — Kubernetes manifests

Raw Kubernetes manifests for resources not managed by Helm (e.g., cluster-scoped resources,
CRDs, network policies). See `docs/16-deployment-architecture.md`.

**Phase 1:** empty — manifests land in Phase 15.
EOF

cat > "$REPO_ROOT/infra/terraform/README.md" <<'EOF'
# `infra/terraform/` — Terraform IaC

Terraform modules for cloud infrastructure (VPC, S3, MSK, OpenSearch, RDS, IAM). See
`docs/16-deployment-architecture.md`.

**Phase 1:** empty — Terraform lands in Phase 16.
EOF

cat > "$REPO_ROOT/infra/observability/README.md" <<'EOF'
# `infra/observability/` — Observability config

Prometheus alerting rules, Grafana dashboards, OpenTelemetry collector config, and Loki/Tempo
pipelines. See `docs/15-observability.md`.

**Phase 1:** empty — observability config lands in Phase 14.
EOF

cat > "$REPO_ROOT/infra/sbom/README.md" <<'EOF'
# `infra/sbom/` — Software Bill of Materials

Generated SBOM artifacts (SPDX and CycloneDX). **Gitignored** — regenerated in CI. See
`docs/13-security-architecture.md` §13.7.
EOF

cat > "$REPO_ROOT/infra/scripts/README.md" <<'EOF'
# `infra/scripts/` — Infrastructure helper scripts

Scripts for infra operations (cluster bootstrap, secrets verification, disaster recovery
drills). See `docs/16-deployment-architecture.md`.

**Phase 1:** empty — scripts land in Phase 15–16.
EOF

# --- tools/ ---
mkdir -p "$REPO_ROOT/tools/scripts" "$REPO_ROOT/tools/proto" "$REPO_ROOT/tools/openapi"

cat > "$REPO_ROOT/tools/README.md" <<'EOF'
# `tools/` — Developer tooling

Scripts, codegen templates, and developer utilities. See
[`docs/17-repository-structure.md`](../docs/17-repository-structure.md) §17.2.7.

## Layout

```
tools/
├── scripts/    # verify-tools, generate, lint, test, build, verify scripts
├── proto/      # buf plugins, proto templates
└── openapi/    # OpenAPI codegen templates
```
EOF

cat > "$REPO_ROOT/tools/proto/README.md" <<'EOF'
# `tools/proto/` — Protobuf tooling

Buf plugins, proto templates, and codegen helpers. See `api/proto/README.md`.
EOF

cat > "$REPO_ROOT/tools/openapi/README.md" <<'EOF'
# `tools/openapi/` — OpenAPI tooling

OpenAPI codegen templates and Spectral ruleset. See `api/openapi/README.md`.
EOF

# --- test/ ---
mkdir -p "$REPO_ROOT/test/load" "$REPO_ROOT/test/integration" "$REPO_ROOT/test/e2e" "$REPO_ROOT/test/fixtures"

cat > "$REPO_ROOT/test/README.md" <<'EOF'
# `test/` — Cross-cutting tests

Load, integration, end-to-end, and contract tests that span multiple services. Per-service unit
tests live alongside their source. See [`docs/17-repository-structure.md`](../docs/17-repository-structure.md)
§17.2.8.

## Layout

```
test/
├── load/          # k6 load tests (Phase 17)
├── integration/   # cross-service integration tests (Phase 14+)
├── e2e/           # end-to-end tests (Phase 18)
└── fixtures/      # shared test data (sample IOCs, provider responses)
```

**Phase 1:** skeleton with `fixtures/` seeded with sample IOC data.
EOF

cat > "$REPO_ROOT/test/load/README.md" <<'EOF'
# `test/load/` — Load tests

k6 load test scripts for the enrichment pipeline. See `docs/14-performance-architecture.md`.

**Phase 1:** empty — load tests land in Phase 17.
EOF

cat > "$REPO_ROOT/test/integration/README.md" <<'EOF'
# `test/integration/` — Integration tests

Cross-service integration tests (e.g., gateway → coordinator → worker → provider mocks).

**Phase 1:** empty — integration tests land in Phase 14+.
EOF

cat > "$REPO_ROOT/test/e2e/README.md" <<'EOF'
# `test/e2e/` — End-to-end tests

Full system E2E tests against a deployed environment. See `docs/17-repository-structure.md`.

**Phase 1:** empty — E2E tests land in Phase 18.
EOF

# Sample IOC fixtures
cat > "$REPO_ROOT/test/fixtures/sample_iocs.json" <<'EOF'
[
  { "type": "ipv4", "value": "8.8.8.8" },
  { "type": "ipv4", "value": "203.0.113.42" },
  { "type": "domain", "value": "example.com" },
  { "type": "domain", "value": "malicious-example.test" },
  { "type": "url", "value": "https://example.com/path" },
  { "type": "email", "value": "user@example.com" },
  { "type": "md5", "value": "d41d8cd98f00b204e9800998ecf8427e" },
  { "type": "sha1", "value": "da39a3ee5e6b4b0d3255bfef95601890afd80709" },
  { "type": "sha256", "value": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" }
]
EOF

cat > "$REPO_ROOT/test/fixtures/README.md" <<'EOF'
# `test/fixtures/` — Shared test data

Sample IOC values, provider response mocks, and normalized record examples used by
unit, integration, and E2E tests across the monorepo.
EOF

# --- providers/ ---
mkdir -p "$REPO_ROOT/providers"

cat > "$REPO_ROOT/providers/README.md" <<'EOF'
# `providers/` — Threat intelligence provider adapters

Each subdirectory is a provider adapter that implements the Provider Interface
(`docs/07-provider-architecture.md` §7.3). Adapters are Go packages compiled into the worker
service.

## Phase 1 status

Skeleton only. Provider adapters land in Phase 7 per the implementation plan.

## Adding a provider

1. Create `providers/<name>/` with:
   - `adapter.go` — implements the Provider interface.
   - `adapter_test.go` — unit tests with mocked HTTP responses.
   - `README.md` — provider-specific docs (auth, rate limits, coverage).
2. Register the adapter in `services/worker/internal/providers/registry.go` (Phase 7).
3. Add provider config to `infra/helm/values.yaml` (Phase 15).

See `docs/07-provider-architecture.md` for the full provider contract.
EOF

# --- .ci/ README ---
cat > "$REPO_ROOT/.ci/README.md" <<'EOF'
# `.ci/` — CI/CD helper scripts

Scripts used by the GitHub Actions workflows and local development to build, test, lint, and
verify the monorepo in the WSL2 Ubuntu environment. These are not part of the shipped product.

## Scripts

| Script | Purpose |
|---|---|
| `wsl_install*.sh` | WSL2 environment setup (one-time) |
| `wsl_env.sh` | Print WSL2 environment info |
| `wsl_probe.sh` | Probe installed toolchain versions |
| `wsl_rustup.sh` | Install rustup + stable toolchain with rustfmt and clippy |
| `generate.sh` | Run `buf generate` + `go mod tidy` |
| `api_go_tidy.sh` | Tidy and build the `api/go` module |
| `go_build.sh` | Vet, build, and test the entire Go workspace |
| `ai_build.sh` | Lint, test, and build the Python AI workspace |
| `parsers_build.sh` | Lint, test, and build the Rust parsers workspace |
| `parsers_fmt.sh` | Format the Rust parsers workspace |
| `ts_build.sh` | Lint, test, and build the TypeScript workspaces |
| `create_services.sh` | Generate the 7 Go service skeletons |
| `fix_*.sh` | One-time fix scripts (package.json, workspace yaml, npmrc) |

## Usage

Most scripts are invoked via `task` or `make` targets (see `Taskfile.yml` / `Makefile`). They
can also be run directly:

```bash
bash .ci/go_build.sh
bash .ci/ai_build.sh
bash .ci/parsers_build.sh
bash .ci/ts_build.sh
```
EOF

echo ">>> skeleton dirs created"
