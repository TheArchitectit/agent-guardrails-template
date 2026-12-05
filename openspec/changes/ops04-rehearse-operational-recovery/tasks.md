# Tasks

## 1. Evidence and implementation

- [ ] 1. Select the isolated staging topology and define measurable recovery objectives, stop conditions, data handling, and responsible operators.
- [ ] 2. Rehearse ordered migrations, readiness/drain, backup restore, and operator-controlled recovery/rollback using synthetic or approved data; verify integrity and record measured outcomes.
- [ ] 3. Review the rehearsal against objectives, record gaps and remediation owners, and publish only a redacted version/outcome/reference tied to image and configuration revisions.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked.

- Tasks 1–3: UNVERIFIED — no staging topology, recovery objectives, ordered migration/backup/restore rehearsal, or measured outcome record exists in the tree.
- Capability spec published (delta consumed): `openspec/specs/operational-recovery-rehearsal/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
