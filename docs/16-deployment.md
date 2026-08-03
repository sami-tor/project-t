# 16 — Deployment

Project-T is cloud-native and portable. It runs on any Kubernetes-capable environment (public cloud,
on-prem, air-gapped) and offers a one-command local dev experience via Docker Compose.

## 16.1 Local Development — Docker Compose

- `docker compose up` brings up: gateway, coordinator, workers, AI layer, Postgres+Timescale+AGE+
  pgvector, OpenSearch, Redis, NATS, MinIO, Vault (dev mode), Linkerd (optional), Grafana stack.
- Seed data and a few mock providers included for first-run experience.
- Hot reload via volume mounts for Go (air), Python (uvicorn --reload), TS (Vite).

## 16.2 Containerization

- **Base images:** distroless/scratch for Go services; slim Python for AI; node-slim for BFF.
- **Builds:** `ko` (Go, reproducible, SBOM), `uv` + multi-stage (Python), Vite + nginx (UI).
- **Pinned by digest**; no `:latest`.
- **Non-root, read-only rootfs, dropped capabilities, seccomp.**
- **Signing:** cosign keyless; SBOM via Syft; provenance attestation.

## 16.3 Kubernetes

- **Helm umbrella chart** with subcharts per service and per dependency (Postgres, OpenSearch,
  Redis, NATS, Vault, observability stack).
- **Values files** per environment: `values-dev.yaml`, `values-staging.yaml`, `values-prod.yaml`,
  `values-airgap.yaml`.
- **Resources/limits** per service; HPA + KEDA autoscaling; PDBs; topology spread across AZs.
- **NetworkPolicies** default deny + per-service egress allowlists.
- **Service mesh:** Linkerd for mTLS, retries, and per-service observability.

## 16.4 GitOps — Argo CD

- **Declarative deploys:** `deploy/argocd/` holds Argo CD `Application` manifests per environment.
- **Sync waves** order: infra (DB/Redis/NATS/OpenSearch) → control plane (gateway/coordinator) →
  data plane (workers) → AI layer → UI.
- **Auto-prune** disabled for safety on prod; manual sync with review.
- **Image updater** promotes signed images from CI to staging, then to prod via promotion PRs.

## 16.5 Terraform (cloud portability)

- **Modules** per cloud: `terraform/modules/{eks,gke,aks,vmware,onprem}` and shared modules for
  VPC, DB, object storage, DNS, IAM.
- **Environments** in `terraform/envs/{dev,staging,prod}`.
- **State** remote (S3/GCS/Azure) with locking; state encryption.
- **Drift detection** via `terraform plan` in CI nightly.

## 16.6 Cloud Compatibility

| Cloud | Compute | DB | Object | Notes |
|---|---|---|---|---|
| AWS | EKS | RDS Postgres | S3 | first-class |
| GCP | GKE | Cloud SQL | GCS | first-class |
| Azure | AKS | Azure Postgres | Blob | first-class |
| On-prem | RKE2/k3s | Postgres (Patroni) | MinIO | air-gap supported |
| Air-gap | any | Postgres | MinIO | all images/models mirrored; no egress |

## 16.7 Deployment Strategies

- **Rolling** (default): maxSurge 25%, maxUnavailable 0; readiness gates honored.
- **Blue/Green** (prod releases): two environments; switch via ingress + automated smoke tests;
  instant rollback.
- **Canary** (risky changes): Argo Rollouts; 5% → 25% → 50% → 100% with SLO-based promotion.
- **Feature flags** (Unleash or in-config) for runtime toggles (AI agents, providers, scoring
  weights).

## 16.8 Database Migrations

- **golang-migrate** (or `pgmigrate`) with versioned SQL files; applied by an init job pre-deploy.
- **Forward-only** in prod; reversible in dev; reviewed via PR.
- **Expand/contract** pattern for breaking schema changes (add → backfill → switch → contract).

## 16.9 Configuration & Secrets

- **Config:** Helm values + ConfigMaps; 12-factor env overrides.
- **Secrets:** External Secrets Operator syncs from Vault/cloud KMS into Kubernetes Secrets; never
  committed.

## 16.10 Air-Gapped Deployment

- All images, Helm charts, Terraform modules, and AI models mirrored to a private registry.
- No runtime egress required; providers that need external sources are disabled or replaced with
  internal/TAXII sources.
- SBOM and signatures verified offline (Rekor access optional via mirrored bundle).

## 16.11 Release Process

1. PR merged → CI builds + signs images + generates SBOM + runs tests/eval.
2. Promote to `staging` via Argo CD image updater; run smoke + load tests.
3. Promotion PR to `prod`; review; Argo CD syncs; canary or blue/green per policy.
4. Post-deploy: SLO watch window; automated rollback on SLO breach.

## 16.12 Rollback

- Argo CD one-click rollback to previous revision; DB migrations are expand/contract-safe so
  rollback does not require schema revert.
- Blue/green: switch back to the previous environment.

## 16.13 Sizing Guidelines (reference)

| Scale | Workers | AI replicas | Postgres | OpenSearch | Redis |
|---|---|---|---|---|---|
| Small (≤1M/day) | 3 | 2 | 2 vCPU/8GB | 2 nodes | 1 shard |
| Medium (≤20M/day) | 12 | 4 | 4 vCPU/16GB + replica | 3 nodes | 3 shards |
| Large (≤100M/day) | 40+ | 8+ (GPU) | 8 vCPU/32GB + 2 replicas | 6+ nodes | 6+ shards |

---

Next: [Repository Structure](./17-repository-structure.md)
