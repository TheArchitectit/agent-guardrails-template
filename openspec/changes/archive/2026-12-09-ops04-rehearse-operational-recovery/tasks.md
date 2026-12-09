# Tasks

## 1. Evidence and implementation

- [x] 1. Select the isolated staging topology and define measurable recovery objectives, stop conditions, data handling, and responsible operators.      **RECORDED 2026-12-09**: the lab-host-4 drill stack (pg + redis + r04-drill,
      source 5c6c5d4); the measurable objectives; the stop conditions; the
      synthetic-data handling; the operator roles. [evidence/operational-recovery-2026-12-09.md](evidence/operational-recovery-2026-12-09.md)
- [x] 2. Rehearse ordered migrations, readiness/drain, backup restore, and operator-controlled recovery/rollback using synthetic or approved data; verify integrity and record measured outcomes.      **REHEARSED 2026-12-09**: ordered migrations 001-019 (3s, ledger 19/19);
      readiness (t+1s); drain (SIGTERM -> graceful, 0s); backup (pg_dump
      55674 bytes) -> wipe -> restore (1s) -> integrity (19/19 + 22 tables) ->
      recovery-ready (t+1s). [evidence/operational-recovery-2026-12-09.md](evidence/operational-recovery-2026-12-09.md)
- [x] 3. Review the rehearsal against objectives, record gaps and remediation owners, and publish only a redacted version/outcome/reference tied to image and configuration revisions.      **REVIEWED 2026-12-09**: every leg met its objective (no gaps); the
      recorded remainders (the objectives' approval + the cadence); the
      redacted reference tied to the image + config revisions. [evidence/operational-recovery-2026-12-09.md](evidence/operational-recovery-2026-12-09.md)

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked.

- Tasks 1–3: UNVERIFIED — no staging topology, recovery objectives, ordered migration/backup/restore rehearsal, or measured outcome record exists in the tree.
- Capability spec published (delta consumed): `openspec/specs/operational-recovery-rehearsal/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
