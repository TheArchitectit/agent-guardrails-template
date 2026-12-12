# policy-and-conformance Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Apply source-trust-class policy to external content so untrusted content cannot self-elevate, and reconstruct full ancestry when it is acted upon.

## Requirements

### Requirement: class-aware policy
<!-- id: POLICY-AND-CONFORMANCE-01 -->

The bundle SHALL be able to express policy on provenance class, including: no destructive action SHALL be justified solely by third-party or unverifiable content.

#### Scenario: destructive action from web content

- **GIVEN** a delete action justified only by fetched third-party content
- **WHEN** policy above is active
- **THEN** mediation SHALL block and escalate.

### Requirement: ancestry reconstruction
<!-- id: POLICY-AND-CONFORMANCE-02 -->

Given any mediated action, the full provenance ancestry of its justifying content SHALL be reconstructable from the ledger.

#### Scenario: audit query

- **GIVEN** an action from a week ago
- **WHEN** an auditor queries its ancestry
- **THEN** the result SHALL list every content input with origin class and digest.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `POLICY-AND-CONFORMANCE-01` (class-aware policy) | **WIRED** | `mcp-server/internal/guardrails/provenance_config.go`, `mcp-server/internal/guardrails/provenance_scan.go` | the bundle expresses class-aware scan policy and an untrusted source is blocked at scan time; the destructive-action consumer that refuses an action justified only by third-party content is NOT wired (BEHAVIOR-PENDING), so no control can demonstrate the action-boundary claim |
| `POLICY-AND-CONFORMANCE-02` (ancestry reconstruction) | **EXERCISED** | `mcp-server/internal/guardrails/provenance_chain.go`, `mcp-server/internal/mcp/tools_indirect_injection.go` | `mcp-server/internal/guardrails/provenance_chain_test.go`, `mcp-server/internal/mcp/tools_indirect_injection_test.go` |
