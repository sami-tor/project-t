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
