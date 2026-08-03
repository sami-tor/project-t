# `api/proto/` — protobuf contracts

This is the protobuf source for Project-T's internal gRPC contracts. It is managed with
[`buf`](https://buf.build).

## Layout

```
proto/
├── buf.yaml          # buf module config (lint + breaking rules)
├── buf.gen.yaml      # codegen plugins (Go bindings → ../go/)
├── buf.lock          # pinned dependencies (generated)
└── projectt/v1/      # the v1 proto package
    ├── health.proto  # HealthService (liveness/readiness/version)
    ├── common.proto  # shared types (Error, pagination, Provenance)
    └── ioc.proto     # IOC types, NormalizedRecord, EnrichRequest/Response
```

## Conventions

- Package: `projectt.v1`. Breaking changes require `projectt.v2`.
- `go_package`: `github.com/project-t/projectt/api/go/projectt/v1;projecttv1`.
- Enum zero values use the `_UNSPECIFIED` suffix.
- Services use the `Service` suffix.
- No `google.protobuf.Any` in public APIs.
- Timestamps are carried as RFC 3339 strings to match the REST surface.

## Commands

```bash
buf lint
buf breaking --against ".git#branch=main,subdir=api/proto"
buf dep update
buf generate
```

See [`api/README.md`](../README.md) for the generated-code policy and CI integration.
