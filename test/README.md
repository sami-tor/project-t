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
