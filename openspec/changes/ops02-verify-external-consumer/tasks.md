# Tasks

## 1. Evidence and implementation

- [ ] 1. Name the pilot consumer and decide whether external Gate 4 applies, recording the boundary and decision owner.
- [ ] 2. Run an isolated end-to-end test with approved test identity that verifies signature, identity, policy result, and effect boundary; bind results to consumer, image, and policy revisions.
- [ ] 3. Publish a redacted evidence reference and outcome; verify receipts and observe-only results are not used as authorization inputs.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked.

- Tasks 1–3: UNVERIFIED — no named pilot consumer, Gate 4 boundary decision, isolated end-to-end run (signature/identity/policy/effect checks), or redacted evidence reference exists in the tree.
- Capability spec published (delta consumed): `openspec/specs/external-consumer-verification/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
