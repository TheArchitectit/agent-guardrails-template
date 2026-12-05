# Tasks

## 1. Build and exercise the Pi consumer fixture

- [ ] 1.1 Construct a synthetic host lifecycle fixture that calls production handler registration and dispatch, with effect counters for file edits and shell/process calls.
- [ ] 1.2 Run safe and unsafe Four Laws scope, classifier pass/block/unavailable, and permission `auto`/`ask`/`blocked` cases; verify decision order and that denials precede effects.
- [ ] 1.3 Run a synthetic secret/PII fixture through the real output-validation lifecycle; compare returned content and classify enforcement versus warning-only behavior.
- [ ] 1.4 Record extension revision, configuration and classifier identity/version, fixture IDs, redacted outcomes, and any unverified behaviors without storing fixture payload values.

## 2. Review consumer claims

- [ ] 2.1 Independently inspect the registered Pi handlers and confirm each result comes from the production event path, not a direct helper call.
- [ ] 2.2 Map the verified evidence separately to Four Laws, classifier, permissions, and output redaction; leave unsupported claims open.

## Workflow follow-up

Do not alter a user Pi installation. Keep all tasks open until the isolated integration run and independent review are recorded.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: GAPS-REMAIN** — tasks 1.1–2.2 are all unchecked; the gap crosswalk (`gaps.md`) names the remaining proof.

- Tasks 1.1–2.2: NOT_RUN — no isolated Pi host-lifecycle fixture run through production handler registration/dispatch, no decision-to-effect ordering evidence, no synthetic secret fixture through the real output-validation lifecycle, and no independent review recorded. The package's workflow follow-up keeps every task open by design until that run exists.
- Capability spec published (delta consumed): `openspec/specs/pi-consumer-runtime-evidence/spec.md` (OPEN: NOT_RUN 2).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
