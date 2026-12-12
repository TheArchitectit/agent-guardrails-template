# go-advisory-evidence Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

The Go advisory evidence record captures the toolchain, source-reachability comparison, residual module-only findings, and bounded build evidence for a reviewed release.

## Requirements

### Requirement: QA-05 evidence identifies its toolchain and scan scope
<!-- id: GO-ADVISORY-EVIDENCE-01 -->
The QA-05 evidence record SHALL identify the exact reviewed Go toolchain and aligned build inputs, compare dated before-and-after source-reachability results, state residual module-only findings, and delimit the verified build scope.

#### Scenario: Evidence record preserves the tested remediation boundary
- **WHEN** a reviewed Go advisory remediation is recorded
- **THEN** its evidence identifies the matching toolchain and build pins, dated before-and-after source-reachability counts, residual module-only findings, and build verification scope.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `GO-ADVISORY-EVIDENCE-01` (QA-05 evidence identifies its toolchain and scan scope) | **EXERCISED** | `openspec/audits/superseded-changes/strengthen-repository-qa/qa-05-evidence.md` | `tests/test_ci_and_advisory_contracts.py` |
