#!/usr/bin/env bash
set -euo pipefail
REPO_ROOT="/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"

# --- docs subdirectories per docs/18-documentation-structure.md ---
mkdir -p "$REPO_ROOT/docs/architecture/adr"
mkdir -p "$REPO_ROOT/docs/security"
mkdir -p "$REPO_ROOT/docs/development"
mkdir -p "$REPO_ROOT/docs/deployment"
mkdir -p "$REPO_ROOT/docs/api"
mkdir -p "$REPO_ROOT/docs/operations"
mkdir -p "$REPO_ROOT/docs/decisions"

# ADR-0000: template
cat > "$REPO_ROOT/docs/architecture/adr/0000-template.md" <<'EOF'
# ADR-0000: [Title]

- **Status:** proposed | accepted | deprecated | superseded by ADR-XXXX
- **Date:** YYYY-MM-DD
- **Deciders:** [names/roles]
- **Supersedes:** [ADR-XXXX, if any]
- **Superseded by:** [ADR-XXXX, if any]

## Context

What is the issue we're facing? What constraints apply? What alternatives exist?

## Decision

What did we decide? Be precise and unambiguous.

## Rationale

Why did we choose this over the alternatives? What are the trade-offs?

## Consequences

- Positive: ...
- Negative: ...
- Neutral: ...

## Compliance

How will we verify adherence to this decision?
EOF

# ADR-0001: Monorepo with polyglot workspaces
cat > "$REPO_ROOT/docs/architecture/adr/0001-monorepo-polyglot-workspaces.md" <<'EOF'
# ADR-0001: Monorepo with polyglot workspaces

- **Status:** accepted
- **Date:** 2025-01-15
- **Deciders:** Lead Engineering Team

## Context

Project-T uses four languages (Go, Python, Rust, TypeScript) across its components. We need a
repository structure that:

- Shares contracts (proto/OpenAPI) as a single source of truth.
- Enables atomic cross-language refactors.
- Provides uniform CI, linting, and dependency management.
- Keeps the barrier to contribution low.

Alternatives:
1. **Polyrepo** — one repo per language/service. Contract drift risk; cross-repo refactors are
   hard; CI duplication.
2. **Monorepo with submodules** — git submodules for shared contracts. Fragile; poor DX.
3. **Monorepo with polyglot workspaces** — single repo, language-native workspace tools.

## Decision

Adopt a monorepo with language-native workspace tools:

- **Go:** `go.work` aggregating `api/go` and `services/*`.
- **Python:** `uv` workspace (`ai/`).
- **Rust:** Cargo workspace (`parsers/`).
- **TypeScript:** pnpm workspace (`web/`, `services/bff/`).
- **Contracts:** `api/` with `buf` (proto) and OpenAPI; generated code committed.

## Rationale

- Contract drift is eliminated — all services depend on the same generated package.
- Atomic refactors across languages are possible in a single PR.
- Each language keeps its idiomatic tooling (no meta-build-system).
- CI can use path-filtered matrix jobs (see `.github/workflows/ci.yml`).

## Consequences

- Positive: single CI, single source of truth, atomic changes, easy onboarding.
- Negative: larger repo; contributors need all 4 toolchains installed (mitigated by WSL2 setup
  scripts and DevContainer).
- Neutral: `go.work` is not used in production builds; each service builds from its own `go.mod`.

## Compliance

- `go work sync` must pass in CI.
- `buf breaking` enforces contract compatibility.
- Dependabot covers all ecosystems.
EOF

# docs/architecture/README.md
cat > "$REPO_ROOT/docs/architecture/README.md" <<'EOF'
# Architecture documentation

This directory holds the implementation plan and Architecture Decision Records (ADRs).

## Contents

- [`implementation-plan.md`](./implementation-plan.md) — phase-by-phase build plan.
- [`adr/`](./adr/) — Architecture Decision Records.

## ADR index

| ADR | Title | Status |
|---|---|---|
| [0000](./adr/0000-template.md) | ADR template | template |
| [0001](./adr/0001-monorepo-polyglot-workspaces.md) | Monorepo with polyglot workspaces | accepted |

## Adding an ADR

1. Copy `0000-template.md` to `NNNN-short-title.md` (next number).
2. Fill in all sections.
3. Open a PR with the ADR and any code changes it justifies.
4. Update this index.
EOF

# docs/security/README.md
cat > "$REPO_ROOT/docs/security/README.md" <<'EOF'
# Security documentation

Supplements [`docs/13-security-architecture.md`](../13-security-architecture.md) with
operational security procedures, threat models, and hardening guides.

## Phase 1

Skeleton. Content lands in Phase 16 (Security Hardening):

- `threat-model.md` — STRIDE/PASTA threat model.
- `hardening-guide.md` — production hardening checklist.
- `secrets-management.md` — Vault integration guide.
- `incident-response.md` — security incident response runbook.
- `disclosure-policy.md` — CVD process (mirrors `SECURITY.md`).
EOF

# docs/development/README.md
cat > "$REPO_ROOT/docs/development/README.md" <<'EOF'
# Development documentation

Guides for setting up and working in the Project-T monorepo.

## Phase 1

- [`setup.md`](./setup.md) — WSL2 Ubuntu 24.04 development environment setup.

## Planned

- `coding-standards.md` — language-specific conventions.
- `testing-guide.md` — how to write and run tests.
- `codegen.md` — buf and OpenAPI codegen workflow.
- `debugging.md` — local debugging with Delve, pdb, and browser devtools.
- `contributing-flow.md` — PR lifecycle (mirrors `CONTRIBUTING.md`).
EOF

# docs/development/setup.md
cat > "$REPO_ROOT/docs/development/setup.md" <<'EOF'
# Development environment setup (WSL2 Ubuntu 24.04)

This guide sets up the Project-T monorepo development environment on **WSL2 Ubuntu 24.04**
on Windows. Linux/macOS native users can skip the WSL2 parts.

## 1. Install WSL2 Ubuntu 24.04

```powershell
# In PowerShell (admin)
wsl --install -d Ubuntu-24.04
wsl --set-default Ubuntu-24.04
```

## 2. Install toolchains

Run the setup scripts from the repo root:

```bash
# Inside WSL2
cd /mnt/c/Users/<you>/Desktop/Projectss/Project-T
bash .ci/wsl_install.sh    # base packages + Go + buf + golangci-lint
bash .ci/wsl_install2.sh   # Node.js (nvm) + pnpm + uv
bash .ci/wsl_install3.sh   # Python + Rust (apt)
bash .ci/wsl_rustup.sh     # rustup + stable + rustfmt + clippy (replaces apt Rust)
```

## 3. Verify

```bash
bash .ci/wsl_probe.sh      # print all tool versions
# or
task verify-tools          # if go-task is installed
```

Expected versions (minimum):
- Go ≥ 1.22
- buf ≥ 1.50
- golangci-lint ≥ 2.0
- Node ≥ 20 (LTS via nvm)
- pnpm ≥ 10
- uv ≥ 0.5
- Python ≥ 3.11
- rustc ≥ 1.75 (rustup stable recommended)
- git ≥ 2.40

## 4. Generate code and build

```bash
task generate   # buf generate + go mod tidy
task lint       # all workspaces
task test       # all workspaces
task build      # all workspaces
# or without go-task:
make generate && make lint && make test && make build
```

## 5. VS Code

Open the repo in VS Code with the WSL Remote extension. The workspace settings
(`.vscode/settings.json`) and recommended extensions (`.vscode/extensions.json`) are
pre-configured.

## Troubleshooting

- **`go: command not found` in non-login shells:** source `~/.bashrc` or use `bash -lc`.
- **pnpm `ERR_PNPM_IGNORED_BUILDS`:** this is a warning that esbuild postinstall was skipped.
  Vite resolves its own esbuild binary at runtime; the build works regardless.
- **Space in Windows username:** the WSL path has a space (`/mnt/c/Users/Marhaba Tech/...`).
  Always quote paths in scripts.
EOF

# docs/deployment/README.md
cat > "$REPO_ROOT/docs/deployment/README.md" <<'EOF'
# Deployment documentation

Guides for deploying Project-T to production. See
[`docs/16-deployment-architecture.md`](../16-deployment-architecture.md) for the architecture.

## Phase 1

Skeleton. Content lands in Phase 15–16:

- `kubernetes.md` — K8s deployment guide.
- `helm.md` — Helm chart configuration.
- `terraform.md` — cloud IaC guide.
- `air-gapped.md` — air-gapped deployment.
- `disaster-recovery.md` — backup and restore procedures.
EOF

# docs/api/README.md
cat > "$REPO_ROOT/docs/api/README.md" <<'EOF'
# API documentation

Supplements [`docs/12-api-design.md`](../12-api-design.md) with generated API references.

## Phase 1

Skeleton. Content lands as endpoints are implemented:

- `grpc.md` — gRPC service reference (generated from proto).
- `rest.md` — REST API reference (generated from OpenAPI).
- `graphql.md` — GraphQL schema (Phase 12+).
- `errors.md` — error code catalog.
- `rate-limits.md` — rate limiting policy.
EOF

# docs/operations/README.md
cat > "$REPO_ROOT/docs/operations/README.md" <<'EOF'
# Operations documentation

Runbooks, SRE guides, and operational procedures. See
[`docs/15-observability.md`](../15-observability.md) and
[`docs/19-rollback-and-dr-strategy.md`](../19-rollback-and-dr-strategy.md).

## Phase 1

Skeleton. Content lands in Phase 14–18:

- `runbooks/` — per-incident runbooks.
- `slo.md` — SLO/SLI definitions.
- `oncall.md` — on-call rotation and escalation.
- `capacity-planning.md` — scaling guide.
- `disaster-recovery.md` — DR drill procedures.
EOF

# docs/decisions/README.md
cat > "$REPO_ROOT/docs/decisions/README.md" <<'EOF'
# Engineering decisions

Records of engineering decisions that are not architecture-level (those are ADRs in
`docs/architecture/adr/`). See [`docs/21-engineering-decisions.md`](../21-engineering-decisions.md)
for the consolidated set.

## Phase 1

Skeleton. Individual decision records will be added as they are made.
EOF

echo ">>> docs subdirs created"
