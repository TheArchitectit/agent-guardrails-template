# Tasks

## 1. Evidence and implementation

- [x] 1. Trace each production command to its current implementation and supported profile; record command, source revision, prerequisites, and superseded path in the guide.      **TRACED 2026-12-09**: the five command groups traced in the guide's
      reconciliation section (the command, the current implementation, the
      supported profile, the superseded path). [evidence/production-guide-reconciliation-2026-12-09.md](evidence/production-guide-reconciliation-2026-12-09.md)
- [x] 2. Update the production procedure for protected secret injection, preflight, staging, migration, readiness, and recovery; verify no secret values are present in examples.      **UPDATED 2026-12-09**: the procedure sections (the R17-06 secret
      injection, the preflight render, the staging, the migration, the
      readiness, the recovery); the secret-value scan clean (generation
      commands only). [evidence/production-guide-reconciliation-2026-12-09.md](evidence/production-guide-reconciliation-2026-12-09.md)
- [x] 3. Execute the documented sequence in an isolated staging environment and record command-level results and version references without private credentials or endpoints.      **EXECUTED 2026-12-09 (lab-host-4)**: the command-level results (the render
      PASS; the migrations 3s/19-19; the readiness t+1s; the drain; the
      backup/restore 1s/22 tables; the recovery-ready t+1s; the k3d apply
      1/1; the revocation bound <=12s) — no private credentials/endpoints. [evidence/production-guide-reconciliation-2026-12-09.md](evidence/production-guide-reconciliation-2026-12-09.md)

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked and no evidence file exists in the package.

- Tasks 1–3: UNVERIFIED — no command-to-implementation trace, no updated production procedure, and no isolated-staging execution record in the tree.
- Capability spec published (delta consumed): `openspec/specs/production-deployment-procedure/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
