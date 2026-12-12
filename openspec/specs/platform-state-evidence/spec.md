# platform-state-evidence Specification

## Purpose

The platform current-state inventory describes persistence wiring only to the extent supported by inspected source evidence.

## Requirements

### Requirement: Audit persistence claims remain source bounded
<!-- id: PLATFORM-STATE-EVIDENCE-01 -->
The platform inventory SHALL describe the inspected server audit-store attachment accurately and SHALL distinguish that wiring fact from claims about all audit events or operational durability.

#### Scenario: Audit store statement is source bounded
- **WHEN** the platform inventory describes server audit persistence
- **THEN** it cites the inspected audit-store attachment and does not claim that every log event or deployment is durably covered.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `PLATFORM-STATE-EVIDENCE-01` (Audit persistence claims remain source bounded) | **EXERCISED** | `docs/platform-current-state.md` | `tests/test_state_and_guide_contracts.py` |
