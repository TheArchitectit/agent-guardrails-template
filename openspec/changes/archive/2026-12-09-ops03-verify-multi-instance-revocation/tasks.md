# Tasks

## 1. Evidence and implementation

- [x] 1. Record selected replica topology, registry distribution path, failover path, and propagation bound; obtain owner approval for the isolated test plan.      **RECORDED 2026-12-09**: the two-instance topology (r03-a/r03-b), the
      shared registry file + the 15s reload distribution path, the failover
      path (client re-routes), the propagation bound (the reload interval). [evidence/multi-instance-revocation-2026-12-09.md](evidence/multi-instance-revocation-2026-12-09.md)
- [x] 2. Run the revocation drill with a synthetic credential and observe each instance before and after failover; verify access is denied within the bound and unrelated test credentials remain unaffected.      **RUN 2026-12-09 (lab-host-4)**: the pre/post observations on both instances;
      the flip (21:31:04Z); **both denied at t+12s** (the same tick — within
      the bound); the unrelated credential unaffected; the failover path
      observes the revocation (the survivor denies). [evidence/multi-instance-revocation-2026-12-09.md](evidence/multi-instance-revocation-2026-12-09.md)
- [x] 3. Record image/config revisions, topology, timestamps, measured bound, and redacted result reference; verify no live credential material is retained.      **RECORDED 2026-12-09**: the image (4765d402…, source 5c6c5d4), the
      registry file + its post-flip sha256, the topology, the timestamps, the
      measured bound (<=12s); synthetic credentials only (no live material). [evidence/multi-instance-revocation-2026-12-09.md](evidence/multi-instance-revocation-2026-12-09.md)

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked.

- Tasks 1–3: UNVERIFIED — no approved drill plan, synthetic-credential revocation drill across replicas/failover, or measured propagation bound is recorded.
- Capability spec published (delta consumed): `openspec/specs/multi-instance-revocation-evidence/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
