# Tasks

## 1. Evidence and implementation

- [ ] 1. Record selected replica topology, registry distribution path, failover path, and propagation bound; obtain owner approval for the isolated test plan.
- [ ] 2. Run the revocation drill with a synthetic credential and observe each instance before and after failover; verify access is denied within the bound and unrelated test credentials remain unaffected.
- [ ] 3. Record image/config revisions, topology, timestamps, measured bound, and redacted result reference; verify no live credential material is retained.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked.

- Tasks 1–3: UNVERIFIED — no approved drill plan, synthetic-credential revocation drill across replicas/failover, or measured propagation bound is recorded.
- Capability spec published (delta consumed): `openspec/specs/multi-instance-revocation-evidence/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
