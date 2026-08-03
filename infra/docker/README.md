# `infra/docker/` — Container images

Dockerfiles for each Project-T service. Images are built with `ko` (Go) or `buildkit` (Python/Rust/TS),
signed with `cosign`, and have SBOMs attached. See `docs/16-deployment-architecture.md`.

**Phase 1:** empty — Dockerfiles land in Phase 15.
