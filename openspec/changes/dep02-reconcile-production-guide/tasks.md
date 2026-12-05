# Tasks

## 1. Evidence and implementation

- [ ] 1. Trace each production command to its current implementation and supported profile; record command, source revision, prerequisites, and superseded path in the guide.
- [ ] 2. Update the production procedure for protected secret injection, preflight, staging, migration, readiness, and recovery; verify no secret values are present in examples.
- [ ] 3. Execute the documented sequence in an isolated staging environment and record command-level results and version references without private credentials or endpoints.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked and no evidence file exists in the package.

- Tasks 1–3: UNVERIFIED — no command-to-implementation trace, no updated production procedure, and no isolated-staging execution record in the tree.
- Capability spec published (delta consumed): `openspec/specs/production-deployment-procedure/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
