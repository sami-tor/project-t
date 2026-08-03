# Governance

Project-T is an open-source project governed transparently by its maintainers and contributors.
This document describes the roles, decision-making process, and project organization.

## 1. Roles

| Role | Description | Granted by |
|---|---|---|
| Contributor | Anyone who submits a merged PR or a substantive issue | Opening a PR |
| Triager | Triage issues, label, route, and close invalid reports | Maintainer invitation |
| Maintainer | Review and merge PRs, set technical direction, release | Existing maintainer vote |
| Lead Maintainer | Final tie-breaker, release manager, security contact | Maintainer vote |

## 2. Decision making

- **Day-to-day:** maintainers review and merge PRs; two approvals for non-trivial changes.
- **Architecture changes:** require an
  [ADR](./docs/architecture/adr/) and maintainer consensus. The documented architecture
  (`docs/00`–`docs/23`) is the source of truth until an ADR updates it.
- **Breaking changes:** require a deprecation plan (see `docs/12-api-design.md` §12.2) and a
  major-version bump once 1.0 ships.
- **Security decisions:** require the lead maintainer and security contact sign-off.

## 3. Project organization

The repository is a monorepo (see `docs/17-repository-structure.md`). Area ownership is declared in
[`.github/CODEOWNERS`](./.github/CODEOWNERS). Each area has at least one maintainer owner.

## 4. Releases

- Pre-1.0: tagged `0.x.y` releases aligned to roadmap phases.
- 1.0+: Semantic Versioning. Releases are cut from `main` after CI is green and the release
  checklist passes.
- Release notes are derived from this [`CHANGELOG.md`](./CHANGELOG.md).

## 5. Code of conduct

All participants must follow the [Code of Conduct](./CODE_OF_CONDUCT.md).
