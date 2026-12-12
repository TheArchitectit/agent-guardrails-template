# Tasks - wire-the-openspec-gate-suite

## 1. Vendor the suite

- [x] 1.1 Copy the 29 gate scripts named by `.guardrails/openspec-gate-suite.json`
  from AIGGP `b8e0b20f` into `scripts/`, plus the modules they import
  (`scripts/lib/{gate_common,project_root,spec_catalog,spec_discovery}`,
  `scripts/lib/gate_common.mjs`, `scripts/lib/project-root.mjs`,
  `scripts/gate_common.py`, `scripts/gate_overlay.py`).
- [x] 1.2 Copy the two `hub/` packages two gates import
  (`hub/safe_redirects.py` for `artifact_hygiene.py`,
  `hub/coherence/{canon,verification}.py` for `openspec_proof_gate.py`) and the
  bundled detector-data defaults the scanners read
  (`templates/silent-success-rules.default.json`,
  `.guardrails/prevention-rules/pattern-rules.schema.json`).
- [x] 1.3 Do NOT overwrite `scripts/regression_check.py` or
  `scripts/guardrails-scan.mjs`: this repository already ships both, and the
  coverage contract is that the gate is named in CI and shipped here.
- [x] 1.4 Record the provenance (upstream ref + what was carried) in
  `.guardrails/openspec-gate-suite.json` `vendored`, and pin the shipped bytes
  in `CHECKSUMS.sha256`.

## 2. Wire CI

- [x] 2.1 `.github/workflows/aiggp-openspec-gates.yml`: one step per gate,
  `if: always()` on every step, actions SHA-pinned, no `paths:` filter.
- [x] 2.2 `scripts/run_gate_suite.py`: the one runner. Four verdicts (OK /
  NOT_RUN / FAIL-ACCEPTED / FAIL), the declared-debt file, the two ratchets,
  and the range-taking gates fed by the push's real range (never `--all` over a
  clean tree).
- [x] 2.3 `.guardrails/openspec-gate-debt.json`: the four NOT_RUN blockers and
  the three accepted failures, each with a reason and an owner.
- [x] 2.4 `scripts/run-openspec-gates.sh`: the local entry point, running the
  SAME policy as CI instead of a second one.

## 3. Repair what the new gates found

- [x] 3.1 `fw-prov-01` exec bits: 93 shebang'd files at `100644` set to
  `100755` in the index (`check_exec_bits.py` OK).
- [x] 3.2 `fw-storage-01` retention bounds: 3 `upload-artifact` steps bounded
  (`artifact_hygiene.py` OK).
- [x] 3.3 `rule-truth-01`: 8 rules in `.guardrails/prevention-rules/semantic-rules.json`
  with no checker are marked `enabled: false` with the reason
  (`rules_check.py` OK).
- [x] 3.4 `base-own-01`: `.guardrails/silent-success-allowlist.json` (empty by
  design), `.guardrails/prevention-rules/silent-success-rules.json` (no enabled
  families), `pattern-rules.schema.json` (`baseline_ownership_check.py`,
  `allowlist_health.py` OK).
- [x] 3.5 `doc-version-01`: four CHANGELOG sections that claimed tags
  `v1.0.0`/`v1.1.0`/`v1.3.0`/`v1.4.0` (the tags are `v1.0`/`v1.1`/`v1.3`/`v1.4`)
  now name the artifact that exists, with a note per section.
- [x] 3.6 Failure registry: six malformed rows COMPLETED (append-only rule
  respected; the true fix commits and patterns were taken from each fix's own
  diff) - `FAIL-4c35b1a8`, `FAIL-e912933d`, `FAIL-3b71d9a2`, `FAIL-4490ed64`,
  `FAIL-a01027ef`, `FAIL-b7cf877c` (`failure_registry_check.py` OK).
- [x] 3.7 `docs/evidence-claim-allowlist.txt`: declare the measured
  false-positive classes (33 findings, none an unimplemented body).
- [x] 3.8 `.gitleaksignore`: one comment reproduced a secret-shaped example
  literal in full; it now describes the example instead of restating it
  (`secret-scan.sh` OK).

## 4. Measure

- [x] 4.1 `gate_coverage_check.py --repo .`: 28 gaps -> **0 gaps** (29/29).
- [x] 4.2 `run_gate_suite.py --summary` at this head: 22 OK, 4 NOT_RUN (named),
  3 FAIL-ACCEPTED (declared), 0 undeclared FAIL.
- [x] 4.3 The remaining reds are recorded, not hidden:
  `version-truth` (7 tags without CHANGELOG sections - release-process record),
  `proof-gate` (4 recorded absences), `completion-audit` (21 unbacked claims,
  the proof backfill's debt; ratchet).
