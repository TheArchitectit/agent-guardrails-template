# Run the AIGGP openspec gate suite in this repository's CI

## Why

`scripts/gate_coverage_check.py --repo .` measured **28 gaps / 29 gates** at
`d0aba59d` (`docs/qa/QUEUE-OVERNIGHT-2026-12-12.md`, Stream A). The repository
shipped two of the fleet's openspec gates (the charset half of the DevGate
checkout and its own regression scan) and ran neither of them through the
suite's uniform report. Every other gate the fleet uses - the proof gate, the
spec-state reconciliation, the traceability ratchet, the completion audit,
`openspec validate`, the text-integrity gates - simply did not run here.

A repository whose requirements are only as good as the gates that check them
cannot leave 28 of 29 unrun and call the tree verified. The suite's own
manifest states the contract: *every repo runs the same openspec gate suite in
its own CI runner; a repo that cannot run a gate reports it NOT_RUN with a
named reason - it never drops the gate silently.*

## What Changes

1. **Vendors the suite.** The 29 gate scripts (plus the modules they import,
   the two `hub/` packages two gates need, and the bundled detector-data
   defaults they read) are copied from the AIGGP `b8e0b20f` tree into
   `scripts/`, `hub/` and `templates/`. `scripts/regression_check.py` and
   `scripts/guardrails-scan.mjs` are NOT overwritten: this repository already
   shipped them, and the coverage contract asks only that the gate be named in
   CI and shipped here. The provenance of every vendored file - the upstream
   ref and what was carried - is recorded in
   `.guardrails/openspec-gate-suite.json` (`vendored`), and the shipped bytes
   are pinned by the generated `CHECKSUMS.sha256`.
   The two full-coherence gates (`negative-controls`, and the fleet's own
   `openspec-validate` CLI dependency) are handled honestly: the CLI is pinned
   and installed in CI, and the battery that drives `python -m hub.coherence`
   reports NOT_RUN with its blocker named rather than pretending.
2. **Wires `.github/workflows/aiggp-openspec-gates.yml`.** One step per gate,
   `if: always()` on every one, so a failing gate cannot turn the rest of the
   suite into skipped steps (the hub lost its own ratchet to a skipped tail
   once). The suite verdict comes from one runner, `scripts/run_gate_suite.py`,
   which distinguishes four outcomes instead of collapsing them:
   - `OK` - the gate passed;
   - `NOT_RUN` - the gate cannot evaluate THIS tree, blocker named;
   - `FAIL-ACCEPTED` - the gate FAILED and the failure is declared debt with a
     reason and an owner in `.guardrails/openspec-gate-debt.json`; the gate's
     own `gate-report: ... FAIL` line is still printed, so accepted debt is
     never rendered as a pass;
   - `FAIL` - failed and undeclared: the step fails.
   Two gates are ratchets, not acceptances: `completion-audit` (unbacked-claim
   count may shrink, never grow) and `proof-gate` (its four recorded-absence
   requirements are named; a fifth fails the run).
3. **Repairs what the newly-wired gates found in this tree**, so the wiring is
   not a list of reds nobody reads:
   - `fw-prov-01` - 93 shebang'd scripts committed `100644` now carry the exec
     bit in the index;
   - `fw-storage-01` - three `upload-artifact` steps gain `retention-days`;
   - `rule-truth-01` - eight `semantic-rules.json` rules that no shipped
     checker implements are disabled, with the reason in the rule;
   - `base-own-01` - the missing `.guardrails/silent-success-allowlist.json`
     (empty by design) and the silent-success overlay + `pattern-rules.schema.json`
     the gates require;
   - `doc-version-01` - four CHANGELOG sections that claimed a release tag
     which never existed (`1.0.0`/`1.1.0`/`1.3.0`/`1.4.0` vs the `v1.0`/`v1.1`/
     `v1.3`/`v1.4` tags) now name the artifact that exists;
   - the failure registry's malformed rows are COMPLETED (never rewritten): the
     three rows missing `fix_commit` and the three missing
     `regression_pattern` now carry the true fix commit and a pattern taken
     from the fix's own diff;
   - `docs/evidence-claim-allowlist.txt` declares the false-positive classes
     the marker gate measured (vendored trees, compiled binaries, detector
     data, the gate's own syntax) - 33 findings, all false positives, none an
     unimplemented body.

## What Changes NOT do

- It does not claim the red gates are green. `version-truth` (seven tags with
  no CHANGELOG section - a release-process record an agent must not fabricate),
  `proof-gate` (four recorded absences) and `completion-audit` (the proof
  backfill's remaining 21) are DECLARED in
  `.guardrails/openspec-gate-debt.json`, printed as failures every run, and
  governed by a ratchet where a count applies.
- It does not invent a package boundary or a name-join manifest to make
  `boundary` and `manifest-join` run; they report NOT_RUN with their blockers.
- It does not weaken any gate's own threshold, pattern or exit code. The one
  data change that reduces a gate's surface is `rule-truth-01`'s: eight rules
  that were *already* unenforced (no checker existed) are now marked disabled
  instead of claiming coverage.

## Verification

`scripts/gate_coverage_check.py --repo .` reads **0 gaps** over 29 gates, and
`scripts/run_gate_suite.py --summary` reports 29/29 gates: the per-gate verdicts
are printed by the workflow itself (one step per gate) and summarized in
`openspec/changes/wire-the-openspec-gate-suite/tasks.md`.
