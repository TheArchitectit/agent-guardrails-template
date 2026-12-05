# Tasks

## 1. Run live compliance probes

- [ ] 1.1 Select an authorized isolated runtime and activated framework/configuration; enumerate concrete probe sources, collection intervals, responsible owner, and redaction requirements.
- [ ] 1.2 Run at least one positive observed-control probe, one absent/unavailable control probe, and the empty-probe refusal through the real MCP/runtime reporting path.
- [ ] 1.3 Export the measured report and compare every covered row to the actual probe observation, runtime identity/config, and collection interval; verify declared/simulated evidence is not counted.
- [ ] 1.4 Review report privacy, integrity/signature or digest metadata, and unknown/unmeasured rows; retain only a redacted artifact and reviewer reference.

## 2. Bound the claim

- [ ] 2.1 Independently verify that no report row is sourced only from a declaration, simulated query, or helper-only test.
- [ ] 2.2 Map remaining unobservable controls and external frameworks to open gaps; avoid a compliance certification claim.

## Workflow follow-up

Keep all tasks open until authorized live probes run and are independently reviewed. If a control has no observable probe, report it as unmeasured.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1–2.2 are all unchecked.

- Tasks 1.1–2.2: NOT_RUN — no authorized isolated-runtime probe run (positive, absent, empty-input refusal), no measured report export comparison, and no independent review. Per the workflow follow-up, controls without observable probes must be reported unmeasured and no compliance certification may be claimed.
- Capability spec published (delta consumed): `openspec/specs/compliance-probe-report-evidence/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
