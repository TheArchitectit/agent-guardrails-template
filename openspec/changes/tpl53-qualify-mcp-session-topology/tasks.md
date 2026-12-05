# Tasks

## 1. Implement and verify

- [x] 1.1 Inventory session state, authentication, routing and resource ownership from the supported entry points. Define the observed modes and their bounds; see the source-pinned inventory in `evidence/2026-11-25-session-topology.md`.
- [x] 1.2 Make render and preflight reject a profile whose replica or routing configuration is inconsistent with its session mode. The public parser also rejects malformed required field types before topology comparison; see the Dec 1 evidence supplement.
- [ ] 1.3 Run an isolated deployment drill for restart, reinitialization, revocation, identity separation and mode-specific traffic routing. Attach image and profile digests.

## 2. Review and archive

- [ ] 2.1 Independently review evidence for all three scenarios, including expired, revoked and mismatched-principal sessions; run pinned strict OpenSpec and relevant repository gates, then archive only after scenario 3 identity binding is evidenced.

The [session source inventory](evidence/2026-11-25-session-topology.md) records the one-process control and the deployment evidence still needed.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1 and 1.2 are verified; task 1.3 (isolated deployment drill) is NOT_RUN and 2.1 rightly stays open until scenario-3 identity binding is evidenced.

- Task 1.1: VERIFIED — source-pinned session inventory `evidence/2026-11-25-session-topology.md`.
- Task 1.2: VERIFIED — `evidence/2026-12-01-process-local-preflight.md` receipt (base `fa518b2`); focused suite re-run 2026-12-04: `python3 -m pytest -q tests/test_render_k8s_profile.py tests/regression/test_process_local_service_ports.py tests/regression/test_process_local_service_protocol.py` — **12 passed, 21 subtests passed**, matching the receipt's count.
- Task 1.3: NOT_RUN — restart, reinitialization, revocation, identity separation and mode-specific routing drill requires an isolated deployment; no image/profile digests recorded.
- Capability spec published (delta consumed): `openspec/specs/mcp-session-topology/spec.md` (OPEN: NOT_RUN 1 — preflight scenario exercised; drill scenarios pending).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
