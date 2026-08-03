# AGENTS.md — Conventions for contributors

This file gives contributors the essential project context to work
effectively in this repository.

## Project

Project-T is an enterprise Cyber Threat Intelligence (CTI) and IOC Enrichment Platform.
**Current phase: Phase 1 — Repository Bootstrap (implementation in progress).** The full design
lives in [`docs/`](./docs). Read [`README.md`](./README.md) first, then the docs in order. The
build plan is in [`docs/architecture/implementation-plan.md`](./docs/architecture/implementation-plan.md).

## Languages (decided)

- **Go** — data plane (gateway, coordinator, workers, providers, normalization, scoring,
  correlation, scheduler, AI gateway).
- **Python** — AI layer (orchestrator, agents, model gateway, memory, eval) behind a gRPC boundary.
- **Rust** — high-performance parsers (IOC/URL/cert/normalization codecs), consumed via gRPC/WASM.
- **TypeScript** — frontend (React + Vite) and BFF.

Contracts are the single source of truth in `api/` (OpenAPI 3.1 + protobuf via `buf`). All code is
generated from there.

## Defensive scope only

Project-T is a **defensive** security platform. Do not add offensive tooling, scanning evasion, or
credential-harvesting capabilities. If a request would lead there, decline and offer a defensive
alternative.

## When implementation begins

- Follow the repository layout in [`docs/17-repository-structure.md`](./docs/17-repository-structure.md).
- Follow the conventions in [`docs/18-documentation-structure.md`](./docs/18-documentation-structure.md)
  and [`docs/19-testing-strategy.md`](./docs/19-testing-strategy.md).
- Every public API operation must be documented in OpenAPI; every provider must pass the provider
  conformance suite.
- No secrets in env, images, or git — use Vault / External Secrets Operator.
- Container images: distroless/scratch, non-root, read-only rootfs, cosign-signed, SBOM via Syft.
- DB migrations: forward-only, expand/contract for breaking changes (golang-migrate).
- Scoring is deterministic and the system of record; AI may only refine within bounded deltas.
- AI agents are grounded (no open internet access); outputs are schema-validated and QA-gated.

## Build/test commands

The repository uses a `Taskfile.yml` (preferred) mirrored by a `Makefile`. From the repo root:

- `task verify-tools` / `make verify-tools` — check all required toolchains are present.
- `task generate` / `make generate` — `buf generate` + OpenAPI codegen.
- `task lint` / `make lint` — lint all workspaces (go, python, rust, ts, markdown, openapi, proto).
- `task test` / `make test` — test all workspaces.
- `task build` / `make build` — build all workspaces.
- `task verify` / `make verify` — lint + test + build + reproducibility check.

Per-workspace commands:
- Go: `go test ./...` (or `gotestsum`), `golangci-lint run`, `go build ./...`
- Python: `uv run pytest`, `uv run ruff check`, `uv run ruff format --check`, `uv run mypy`
- Rust: `cargo test`, `cargo clippy -- -D warnings`, `cargo fmt --check`
- TS: `pnpm -r test`, `pnpm -r lint`, `pnpm -r build`
- Load (Phase 17+): `k6 run test/load/enrich.js`
- Codegen: `buf generate` (in `api/proto/`), `oapi-codegen` (in `api/openapi/`)

## Docs conventions

- Markdown (CommonMark + GFM); Mermaid for diagrams; ADRs in `docs/architecture/adr/NNNN-title.md`.
- Do not add or remove comments in code unless asked. Do not create throwaway doc files.
- Keep docs in sync with code; CI lints markdown and checks links.
