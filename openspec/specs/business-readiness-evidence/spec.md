# business-readiness-evidence Specification

## Purpose
Keep business readiness claims for Agent Guardrails bound to what was
specified, tested, observed, and accepted for one named use and deployment.

## Requirements

### Requirement: A business readiness claim is revision and scope bound
<!-- id: doc-business-readiness-01 -->
A business-readiness record SHALL identify the exact source revision,
configuration, supported client surface, use case, deployment profile,
required controls, evidence class, and accountable accepting role for every
claim. A source description or synthetic test SHALL NOT be presented as live
deployment evidence or business acceptance.

#### Scenario: Complete record supports a bounded statement
- **WHEN** each required control has a current source and environment binding,
  its evidence class and result are recorded, and the accepting owner is named
- **THEN** the record may state readiness only for that use case, configuration,
  client surface, and deployment profile

#### Scenario: Missing source or evidence class
- **WHEN** a required claim has no exact source revision or mixes a test result
  with a live observation
- **THEN** the record labels that claim `NOT_RUN` or `UNPROVEN` and does not
  present the use as accepted

### Requirement: Unknown owner decisions remain open
<!-- id: doc-business-readiness-02 -->
A readiness record SHALL identify each required owner decision and keep the
decision open when its owner, environment, criteria, or receipt is unavailable.
Upstream CI, a synthetic fixture, an archived change, or a checked planning
task SHALL NOT be treated as customer or operator acceptance.

#### Scenario: Owner or environment has not been selected
- **WHEN** a business, security, privacy, data, platform, release, or service
  decision has no accountable owner or selected deployment
- **THEN** the record states `NOT_RUN`, names the missing input and role, and
  routes it to that owner

#### Scenario: CI passes without an adopter receipt
- **WHEN** upstream checks pass but the adopter has not tested its own protected
  promotion path or runtime boundary
- **THEN** upstream checks remain source-revision evidence and adopter
  acceptance remains open

### Requirement: Missing required evidence blocks readiness acceptance
<!-- id: gate-enterprise-readiness-01 -->
A readiness record SHALL report its selected use as accepted only when every
required control has current evidence at the declared class and an accountable
owner has accepted that bounded scope. A required open, failed, stale, skipped,
`NOT_RUN`, or `UNPROVEN` control SHALL block acceptance and be named as a gap.

#### Scenario: Required controls and owners accept one profile
- **WHEN** all required controls have current receipts and the accountable
  owners accept the named use and profile
- **THEN** the record may report acceptance for that profile with the receipts
  and remaining limitations

#### Scenario: One required control or owner receipt is missing
- **WHEN** any required control is failed, stale, skipped, not run, unproven,
  or lacks owner acceptance
- **THEN** the record names the blocker and does not report the selected use as
  accepted

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `doc-business-readiness-01` (A business readiness claim is revision and scope bound) | **EXERCISED** | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md` | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md`, `openspec/changes/archive/2026-12-09-assess-business-readiness/acceptance-record.md`, `tests/test_record_deliverables.py` |
| `doc-business-readiness-02` (Unknown owner decisions remain open) | **EXERCISED** | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md` | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md`, `openspec/changes/archive/2026-12-09-assess-business-readiness/acceptance-record.md`, `tests/test_record_deliverables.py` |
| `gate-enterprise-readiness-01` (Missing required evidence blocks readiness acceptance) | **EXERCISED** | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md` | `openspec/changes/archive/2026-12-09-assess-business-readiness/evidence/s4-terminus-closeout-2026-12-09.md`, `openspec/changes/archive/2026-12-09-assess-business-readiness/acceptance-record.md`, `tests/test_record_deliverables.py` |
