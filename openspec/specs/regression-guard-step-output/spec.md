# regression-guard-step-output Specification

## Purpose

Defines safe, valid output records for Regression Guard's PR commit-analysis
step.

## Requirements

### Requirement: PR commit analysis emits valid consumed outputs
<!-- id: REGRESSION-GUARD-STEP-OUTPUT-01 -->

The PR commit-analysis step SHALL emit the numeric `bug_fix_count` consumed by
downstream workflow steps, and SHALL NOT write a multiline commit-subject
value as a single-line `GITHUB_OUTPUT` record.

#### Scenario: mixed commit subjects

- **GIVEN** a PR subject list containing ordinary and conventional fix
  subjects
- **WHEN** the analysis step writes its GitHub Actions outputs
- **THEN** `bug_fix_count` equals the number of matching fix subjects and each
  output record is a valid single line
- **AND** no unused subject-list output is emitted

#### Scenario: regression guard test is included in Python suite execution
- **GIVEN** the focused regression is stored under `tests/regression/`
- **WHEN** CI discovers and runs its declared Python test suites
- **THEN** `tests/regression` has an inventory row with a positive test floor
  and a command that executes that suite

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `REGRESSION-GUARD-STEP-OUTPUT-01` (PR commit analysis emits valid consumed outputs) | **EXERCISED** | `.github/workflows/regression-guard.yml` | `tests/regression/test_regression_guard_regression_FAIL_b7cf877c.py` |
