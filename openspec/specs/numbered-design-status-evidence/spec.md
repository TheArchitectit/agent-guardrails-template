# numbered-design-status-evidence Specification

## Purpose

Numbered design documents retain dated context while making current evidence and residual requirements reviewable.

## Requirements

### Requirement: Reconciled claims retain dates and evidence
<!-- id: NUMBERED-DESIGN-STATUS-EVIDENCE-01 -->
A reconciled numbered design status claim SHALL retain its historical date, cite the inspected source or named test evidence, and state any requirement or verification scope that remains unresolved.

#### Scenario: Dated claim retains evidence and residuals
- **WHEN** a numbered design status claim is reconciled
- **THEN** its historical date and supporting source or test references remain visible and unresolved requirements or verification limits are stated.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `NUMBERED-DESIGN-STATUS-EVIDENCE-01` (Reconciled claims retain dates and evidence) | **EXERCISED** | `openspec/changes/archive/2026-11-26-legacy01-stale-numbered-design-claims/evidence.md` | `tests/test_state_and_guide_contracts.py` |
