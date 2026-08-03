# 18 — Documentation Structure

Project-T ships a complete, audience-aware documentation set. Docs live in `docs/` and are
rendered in the repo (Markdown) and on a docs site (MkDocs Material / Docusaurus — Phase 2).

## 18.1 Documentation Tree

```
docs/
├── README.md (index)
├── 00-executive-summary.md
├── 01-system-objectives.md
├── 02-technology-stack.md
├── 03-high-level-architecture.md
├── 04-detailed-component-architecture.md
├── 05-ai-architecture.md
├── 06-ai-orchestrator.md
├── 07-provider-architecture.md
├── 08-normalization-engine.md
├── 09-risk-scoring-engine.md
├── 10-correlation-engine.md
├── 11-database-design.md
├── 12-api-design.md
├── 13-security-architecture.md
├── 14-performance-architecture.md
├── 15-observability.md
├── 16-deployment.md
├── 17-repository-structure.md
├── 18-documentation-structure.md
├── 19-testing-strategy.md
├── 20-roadmap.md
├── 21-engineering-decisions.md
├── 22-portfolio-review.md
├── 23-final-deliverables.md
├── api/                  # generated API reference (OpenAPI render)
├── architecture/         # diagrams (Mermaid/C4), ADRs
│   └── adr/              # Architecture Decision Records
├── providers/            # per-provider integration guides
├── security/
│   ├── threat-model/
│   └── incident-response.md
├── development/
│   ├── setup.md
│   ├── conventions.md
│   ├── contributing.md
│   └── testing.md
├── deployment/
│   ├── docker-compose.md
│   ├── kubernetes.md
│   ├── helm.md
│   ├── terraform.md
│   ├── airgap.md
│   └── cloud-{aws,gcp,azure}.md
├── troubleshooting/
└── faq.md
```

## 18.2 Audience Map

| Audience | Start here |
|---|---|
| New contributors | `README.md` → `development/setup.md` → `development/conventions.md` → `development/contributing.md` |
| Architects | `03-high-level-architecture.md` → `04-detailed-component-architecture.md` → `21-engineering-decisions.md` |
| Security reviewers | `13-security-architecture.md` → `security/threat-model/` |
| DevSecOps | `16-deployment.md` → `deployment/*` → `15-observability.md` |
| AI engineers | `05-ai-architecture.md` → `06-ai-orchestrator.md` → `ai/` code |
| Provider authors | `07-provider-architecture.md` → `providers/_template/` → `08-normalization-engine.md` |
| API consumers | `12-api-design.md` → `api/` reference |
| Product/business | `00-executive-summary.md` → `20-roadmap.md` |

## 18.3 Conventions

- **Markdown** (CommonMark + GitHub Flavored) for all docs.
- **Mermaid** for diagrams (rendered on GitHub and the docs site).
- **ADR format** in `architecture/adr/NNNN-title.md` (Context, Decision, Status, Consequences).
- **Versioning:** docs versioned with the repo; a `docs/CHANGELOG.md` tracks doc changes.
- **Examples:** every API doc includes request/response examples; every provider doc includes a
  sample payload and mapper.
- **Tone:** professional, concise, no marketing fluff; "you" for the reader.

## 18.4 Docs Site (Phase 2)

- MkDocs Material (or Docusaurus) with search, versioning, and API reference rendering.
- Auto-built from `docs/` via CI; published to GitHub Pages or a custom domain.

## 18.5 In-Repo Doc Health

- CI checks: markdown lint, link checking, mermaid syntax validation, no TODOs in published docs.
- Coverage check: every public API operation documented; every provider has a guide.

---

Next: [Testing Strategy](./19-testing-strategy.md)
