# conformance-and-evidence Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Prove sandbox confinement against escape fixtures and record the isolation level actually in force in every execution result and compliance report.

## Requirements

### Requirement: escape-fixture conformance
<!-- id: CONFORMANCE-AND-EVIDENCE-01 -->

Each level SHALL certify against a public escape-fixture suite covering filesystem, network, process-namespace, and secret-access escape attempts. Any successful escape SHALL revoke the level's certification for that runtime version.

#### Scenario: network escape succeeds

- **GIVEN** a fixture that reaches a forbidden endpoint
- **WHEN** the suite runs
- **THEN** the level SHALL be reported non-conformant for that runtime version with the fixture named.

### Requirement: isolation in evidence
<!-- id: CONFORMANCE-AND-EVIDENCE-02 -->

Every evidence envelope SHALL carry the workload's isolation level and the enforcing runtime's identity and version.

#### Scenario: missing level field

- **GIVEN** an envelope without isolation level
- **WHEN** validated
- **THEN** it SHALL be rejected.
