<!-- Thank you for contributing to Project-T. Please fill in every section. -->

## Summary

<!-- What does this PR do, and why? One paragraph. -->

## Related issues

<!-- "Closes #123", "Refs #456", or "N/A". -->

## Change type

<!-- Check one. -->
- [ ] feat (new feature)
- [ ] fix (bug fix)
- [ ] docs (documentation)
- [ ] refactor
- [ ] test
- [ ] chore / build / ci
- [ ] perf

## Architecture impact

- [ ] No architecture change.
- [ ] Architecture change — ADR added/updated in `docs/architecture/adr/`.
- [ ] Public contract change (`api/`) — `buf breaking` and OpenAPI diff reviewed.

## Checklist

<!-- All boxes must be checked for the PR to be mergeable. -->

- [ ] I read [CONTRIBUTING.md](../CONTRIBUTING.md) and [AGENTS.md](../AGENTS.md).
- [ ] The change is **defensive** in scope (no offensive tooling / scanning evasion / credential
      harvesting).
- [ ] `task lint`, `task test`, and `task build` all pass locally.
- [ ] If contracts changed: I ran `task generate` and committed reproducible generated code.
- [ ] Tests added/updated for the change; no coverage drop on core engines.
- [ ] Documentation added/updated (READMEs, ADRs, CHANGELOG entry under `[Unreleased]`).
- [ ] No secrets, credentials, or PII committed.
- [ ] Commits follow [Conventional Commits](https://www.conventionalcommits.org/).

## Notes for reviewers

<!-- Anything reviewers should pay attention to, risky areas, or follow-ups. -->

## Screenshots / logs (if applicable)

<!-- For UI or observable behavior changes. -->
