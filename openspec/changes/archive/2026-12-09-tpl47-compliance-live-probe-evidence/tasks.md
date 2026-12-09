# Tasks

## 1. Run live compliance probes

- [x] 1.1 Select an authorized isolated runtime and activated framework/configuration; enumerate concrete probe sources, collection intervals, responsible owner, and redaction requirements.      **RECORDED 2026-12-09 (lab-host-4)**: the isolated runtime (local profile +
      the attestation); eu_ai_act activated (the default compliance config);
      the probe sources (server-owned + MultiAgent + engine); the per-
      invocation collection interval; the owner + the redaction requirement. [evidence/compliance-live-probe-2026-12-09.md](evidence/compliance-live-probe-2026-12-09.md)
- [x] 1.2 Run at least one positive observed-control probe, one absent/unavailable control probe, and the empty-probe refusal through the real MCP/runtime reporting path.      **RUN 2026-12-09**: the positive probes (art_9/art_12/art_13 active —
      live detail), the absent/unavailable probe (art_10 fail-closed content
      filter), the empty-probe refusal (art_11 no-probe -> unknown/unmeasured;
      the bogus requirement refusal). [evidence/compliance-live-probe-2026-12-09.md](evidence/compliance-live-probe-2026-12-09.md)
- [x] 1.3 Export the measured report and compare every covered row to the actual probe observation, runtime identity/config, and collection interval; verify declared/simulated evidence is not counted.      **RUN 2026-12-09**: the report export (score 37.5; methodology
      measured-runtime-probes-v1; unmeasured art_11/art_50 listed separately);
      every covered row matches the check_compliance observation. [evidence/compliance-live-probe-2026-12-09.md](evidence/compliance-live-probe-2026-12-09.md)
- [x] 1.4 Review report privacy, integrity/signature or digest metadata, and unknown/unmeasured rows; retain only a redacted artifact and reviewer reference.      **REVIEWED 2026-12-09**: privacy (status rows only); the integrity
      metadata (methodology version + generated_at — recorded as observed);
      the unmeasured rows; the redacted artifact retained. [evidence/compliance-live-probe-2026-12-09.md](evidence/compliance-live-probe-2026-12-09.md)

## 2. Bound the claim

- [x] 2.1 Independently verify that no report row is sourced only from a declaration, simulated query, or helper-only test.      **VERIFIED 2026-12-09**: every row from a live probe (the live detail
      strings; the declared paired with the measured; the unmeasured listed). [evidence/compliance-live-probe-2026-12-09.md](evidence/compliance-live-probe-2026-12-09.md)
- [x] 2.2 Map remaining unobservable controls and external frameworks to open gaps; avoid a compliance certification claim.      **MAPPED 2026-12-09**: art_11/art_50 (no probe) + the content_filter
      semantic (no backend) -> open gaps; no certification claim. [evidence/compliance-live-probe-2026-12-09.md](evidence/compliance-live-probe-2026-12-09.md)

## Workflow follow-up

Keep all tasks open until authorized live probes run and are independently reviewed. If a control has no observable probe, report it as unmeasured.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1–2.2 are all unchecked.

- Tasks 1.1–2.2: NOT_RUN — no authorized isolated-runtime probe run (positive, absent, empty-input refusal), no measured report export comparison, and no independent review. Per the workflow follow-up, controls without observable probes must be reported unmeasured and no compliance certification may be claimed.
- Capability spec published (delta consumed): `openspec/specs/compliance-probe-report-evidence/spec.md` (OPEN: NOT_RUN 1).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
