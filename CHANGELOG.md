# Changelog

All notable changes to Project-T are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) once 1.0.0 is released.
Pre-1.0 versions (`0.x.y`) track the roadmap phases in
[`docs/20-roadmap.md`](./docs/20-roadmap.md).

## [Unreleased]

### Added — Phase 1: Repository Bootstrap

- Monorepo foundation with Go, Python, Rust, and TypeScript workspaces.
- Shared contract workspace (`api/`) with protobuf (`buf`) and OpenAPI 3.1 skeletons.
- Generated Go bindings for the `projectt.v1` proto package (health, common, ioc).
- Seven Go data-plane services with real `/healthz`, `/readyz`, `/version` endpoints and graceful
  shutdown: `gateway`, `coordinator`, `search`, `admin`, `worker`, `ai-gateway`, `scheduler`.
- TypeScript BFF (`services/bff/`) using Hono.
- React + Vite + TypeScript + Tailwind frontend skeleton (`web/`) with a health page.
- Python AI workspace (`ai/`) with `uv`, `ruff`, `mypy`, `pytest`.
- Rust parsers workspace (`parsers/`) with `cargo`, `rustfmt`, `clippy`.
- Developer tooling: `Makefile`, `Taskfile.yml`, `.editorconfig`, `.golangci.yml`,
    `.markdownlint.json`, `.prettierrc.json`, `pnpm-workspace.yaml`.
- GitHub Actions CI: formatting, linting, unit tests, build, secret scanning, dependency scanning,
    license validation, markdown lint, OpenAPI validation, proto validation (`buf lint` +
    `buf breaking`).
- Community files: `LICENSE` (Apache-2.0), `NOTICE`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`,
    `SECURITY.md`, `GOVERNANCE.md`, `MAINTAINERS.md`, `ADOPTERS.md`.
- Issue templates (bug, feature) and a pull request template.
- Dependabot configuration for Go modules, npm, pip, GitHub Actions, and Docker.
- ADR structure (`docs/architecture/adr/`) with ADR-0000 and ADR-0001.
- Documentation subdirectories per `docs/18-documentation-structure.md`.
- VSCode workspace settings and recommended extensions.
- DevContainer configuration (Docker required; activated in Phase 15).
- WSL2 setup scripts under `tools/scripts/` for the verified Linux-on-Windows dev environment.

### Documentation

- Architecture documentation set (`docs/00`–`docs/23`) from the design phase.
- Implementation plan (`docs/architecture/implementation-plan.md`).

## [0.1.0] — Architecture & Documentation Phase

- Complete pre-implementation design: 24 architecture documents, root `README.md`, `AGENTS.md`,
  and `docs/README.md` index. See [`docs/23-final-deliverables.md`](./docs/23-final-deliverables.md)
  for the manifest.
