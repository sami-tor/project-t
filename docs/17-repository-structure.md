# 17 — Repository Structure

Project-T is a **monorepo** containing all services, providers, AI agents, infra, docs, and tests.
A monorepo preserves cross-language contract consistency (single `proto/` and `openapi/` source of
truth) and simplifies CI, releases, and contributor onboarding.

```
project-t/
├── README.md
├── LICENSE
├── NOTICE
├── CONTRIBUTING.md
├── CODE_OF_CONDUCT.md
├── SECURITY.md
├── CHANGELOG.md
├── ADOPTERS.md
├── GOVERNANCE.md
├── MAINTAINERS.md
├── AGENTS.md                      # agent guidelines for coding assistants
├── .devin/                        # CLI configuration (skills, config)
├── .github/
│   ├── workflows/                 # CI: build, test, security, release, docs
│   ├── ISSUE_TEMPLATE/
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── CODEOWNERS
├── docs/                          # this documentation set
│   ├── 00-executive-summary.md ... 23-final-deliverables.md
│   ├── api/                       # generated API reference
│   ├── architecture/              # diagrams (Mermaid/C4)
│   ├── providers/                 # provider integration guides
│   ├── security/                  # threat model, incident response
│   ├── development/               # setup, conventions
│   ├── deployment/                # install guides per cloud
│   ├── troubleshooting/
│   └── faq.md
├── api/                           # contracts (single source of truth)
│   ├── openapi/                   # OpenAPI 3.1 specs
│   └── proto/                     # protobuf + buf config
├── services/
│   ├── gateway/                   # Go — API gateway
│   ├── coordinator/               # Go — enrichment coordinator
│   ├── search/                    # Go — search & graph API
│   ├── admin/                     # Go — admin & jobs API
│   ├── worker/                    # Go — enrichment workers
│   │   ├── provider-engine/
│   │   ├── normalization/
│   │   ├── scoring/
│   │   └── correlation/
│   ├── ai-gateway/                # Go — AI gRPC boundary
│   ├── scheduler/                 # Go — cron scheduler
│   └── bff/                       # TS — backend-for-frontend
├── ai/                            # Python — AI layer
│   ├── orchestrator/
│   ├── agents/
│   │   ├── classification/ ... qa/
│   ├── model-gateway/
│   ├── memory/
│   └── eval/
├── parsers/                       # Rust — high-performance IOC/URL/cert parsers
├── providers/                     # provider plugins (one dir per provider)
│   ├── virustotal/
│   ├── abuseipdb/
│   ├── greynoise/
│   ├── shodan/
│   ├── urlhaus/
│   ├── threatfox/
│   ├── otx/
│   ├── malwarebazaar/
│   ├── misp/
│   ├── taxii/
│   ├── rdap/
│   ├── ctlogs/
│   ├── asn/
│   └── _template/                 # provider scaffold template
├── web/                           # React + TS frontend
│   ├── src/
│   └── e2e/
├── infra/
│   ├── docker/                    # Dockerfiles per service
│   ├── compose/                   # docker-compose for dev
│   ├── helm/                      # umbrella + subcharts
│   ├── argocd/                    # Argo CD apps
│   ├── terraform/                 # modules + envs
│   └── k8s/                       # manifests, NetworkPolicies, Kyverno
├── tools/
│   ├── codegen/                   # oapi-codegen / buf scripts
│   ├── release/                   # GoReleaser configs
│   └── scripts/                   # dev helpers
├── test/
│   ├── load/                      # k6 scripts
│   ├── security/                  # ZAP/nuclei configs
│   ├── golden/                    # AI golden set
│   └── fixtures/                  # sample IOCs, provider payloads
└── .ci/                           # shared CI helpers
```

## 17.1 Folder Explanations

| Folder | Purpose |
|---|---|
| `api/` | Single source of truth for REST (OpenAPI) and gRPC (proto) contracts; consumed by codegen in all languages. |
| `services/` | Go data-plane services + TS BFF; each independently deployable. |
| `ai/` | Python AI layer: orchestrator, agents, model gateway, memory, eval. |
| `parsers/` | Rust parsers consumed via gRPC/WASM for untrusted-input handling. |
| `providers/` | Provider plugins; each ships a binary, `provider.yaml` manifest, mapper, and tests. `_template/` is the scaffold. |
| `web/` | React frontend + E2E tests. |
| `infra/` | All deployment artifacts: Dockerfiles, Compose, Helm, Argo CD, Terraform, k8s policies. |
| `tools/` | Codegen, release, and dev tooling. |
| `test/` | Cross-cutting tests: load, security, AI golden set, fixtures. |
| `docs/` | The documentation set (this file's siblings). |
| `.github/` | CI workflows, templates, codeowners. |
| `.devin/` | Coding assistant configuration (skills, config). |

## 17.2 Cross-Cutting Conventions

- **One contract source:** `api/` is the only place schemas are authored; everything else is
  generated.
- **One CI:** `.github/workflows/` builds, tests, scans, and signs all components with matrix jobs.
- **One release:** coordinated via GoReleaser (Go), `uv build` (Python), Helm chart versioning.
- **Per-service READMEs** document build/test/run commands.
- **`AGENTS.md`** at root documents conventions for contributors (build commands, test
  commands, style).

---

Next: [Documentation Structure](./18-documentation-structure.md)
