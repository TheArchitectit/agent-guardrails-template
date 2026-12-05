# Compliance Probe Report Evidence Specification

Status: OPEN (NOT_RUN 1)

## Purpose

Defines that measured compliance report coverage is bound to live probe observations rather than declarations or simulated collection.

## Requirements

### Requirement: Compliance report coverage is bound to live probe observations
<!-- id: tpl-47-compliance-live-probes -->
A measured compliance report SHALL derive each covered control only from a named live probe result tied to the tested runtime, active configuration, and collection interval. Declared status, simulated collection, and helper-only results SHALL NOT count as live observations. Unavailable or unmeasured controls SHALL remain distinguishable from observed controls, and empty probe input SHALL NOT produce a measured report.

#### Scenario: report includes an observed control and an unknown control
- **GIVEN** an authorized isolated runtime with one live probe reporting an observed control and another control with no usable probe
- **WHEN** the measured report is generated and exported
- **THEN** the observed row links to its named probe/source and runtime interval, while the unprobed control remains unknown or unmeasured and does not increase measured coverage

#### Scenario: declarations or simulated collection are the only inputs
- **GIVEN** a compliance declaration or legacy simulated query with no live probe observation
- **WHEN** measured reporting is requested
- **THEN** the report does not count that input as observed coverage and labels it as declared, simulated, or unsupported according to the actual path

#### Scenario: no probes are available
- **GIVEN** an empty or unusable probe set
- **WHEN** a measured report is requested
- **THEN** the operation refuses or reports a non-measured result and emits no successful coverage claim

#### Scenario: exported evidence contains sensitive fields
- **GIVEN** a probe result or configuration includes credentials, personal data, raw query output, or private endpoints
- **WHEN** the evidence artifact is retained
- **THEN** sensitive values are removed or appropriately redacted while probe identity, observation status, and verification references remain reviewable

## Requirement Closure

Published 2026-12-04 from
[`changes/tpl47-compliance-live-probe-evidence/specs/compliance-probe-report-evidence/spec.md`](../../changes/tpl47-compliance-live-probe-evidence/specs/compliance-probe-report-evidence/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Compliance report coverage is bound to live probe observations` | **NOT_RUN** | Measured probe/report code exists (per gap crosswalk) but no live run recorded | Pending: authorized isolated-runtime probe runs (tasks 1.1–1.4) and independent review (2.1–2.2) |
