# Tasks

## 1. Evidence and implementation

- [x] 1. Add deterministic rendering for one explicitly supported private profile and verify the output contains no unresolved placeholders.      **DONE 2026-12-09**: the process-local-single-instance profile renders
      deterministically (preflight PASS); the unresolved-placeholder scan: 0. [evidence/kubernetes-profile-render-2026-12-09.md](evidence/kubernetes-profile-render-2026-12-09.md)
- [x] 2. Validate profile, listener reachability, Service, ingress, authentication references, and probes as a unit; verify invalid or inconsistent output is rejected before apply.      **VALIDATED 2026-12-09**: the unit validation (9 tests + 10 subtests —
      the qualified objects, replica/HPA bounds, field types, rollout,
      session-mode consistency, wire-YAML, profile masking); the preflight
      rejects before apply (the renderer never applies). [evidence/kubernetes-profile-render-2026-12-09.md](evidence/kubernetes-profile-render-2026-12-09.md)
- [x] 3. Document exact render, preflight, apply, and evidence-redaction commands; run them against a disposable supported cluster and record the image/config revision and outcome.      **RUN 2026-12-09 (lab-host-4, k3d)**: the apply + the gauntlet (the image
      import, the pull policy, the four operator secrets, the R17-06 trio,
      the CORS/SSLMODE/TLS/bind findings, the in-cluster datastores, the
      attestation) — **1/1 Running, endpoint 8080+8081 registered**. [evidence/kubernetes-profile-render-2026-12-09.md](evidence/kubernetes-profile-render-2026-12-09.md)

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1–3 are unchecked; the render/preflight base exists but no rollout evidence was recorded.

- Task 1: PARTIAL/UNVERIFIED — `scripts/render_k8s_profile.py` implements deterministic render + preflight and `tests/test_render_k8s_profile.py` (9 tests) passes in the suite, but no explicit "one supported private profile" evidence record exists.
- Task 2: UNVERIFIED — unit-level rejection covered by the render tests; no unit-of-validation record (profile, listener reachability, Service, ingress, auth, probes) is retained.
- Task 3: NOT_RUN — no disposable-cluster render/preflight/apply/redaction command record.
- Capability spec published (delta consumed): `openspec/specs/kubernetes-profile-evidence/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
