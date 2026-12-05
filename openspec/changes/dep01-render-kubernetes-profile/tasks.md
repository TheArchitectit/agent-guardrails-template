# Tasks

## 1. Evidence and implementation

- [ ] 1. Add deterministic rendering for one explicitly supported private profile and verify the output contains no unresolved placeholders.
- [ ] 2. Validate profile, listener reachability, Service, ingress, authentication references, and probes as a unit; verify invalid or inconsistent output is rejected before apply.
- [ ] 3. Document exact render, preflight, apply, and evidence-redaction commands; run them against a disposable supported cluster and record the image/config revision and outcome.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked; the render/preflight base exists but no rollout evidence was recorded.

- Task 1: PARTIAL/UNVERIFIED — `scripts/render_k8s_profile.py` implements deterministic render + preflight and `tests/test_render_k8s_profile.py` (9 tests) passes in the suite, but no explicit "one supported private profile" evidence record exists.
- Task 2: UNVERIFIED — unit-level rejection covered by the render tests; no unit-of-validation record (profile, listener reachability, Service, ingress, auth, probes) is retained.
- Task 3: NOT_RUN — no disposable-cluster render/preflight/apply/redaction command record.
- Capability spec published (delta consumed): `openspec/specs/kubernetes-profile-evidence/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
