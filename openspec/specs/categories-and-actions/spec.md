# categories-and-actions Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Declare semantic content categories and their mediation actions in the policy bundle, name the classifier behind each decision, and fail conservatively at boundaries no category claims.

## Requirements

### Requirement: bundle-declared categories
<!-- id: CATEGORIES-AND-ACTIONS-01 -->

Content categories and their actions SHALL be declared in the policy bundle. A category without a declared action set, corpus reference, and failure-mode statement SHALL be invalid.

#### Scenario: vague category rejected

- **GIVEN** a bundle adding a category with no corpus or failure modes
- **WHEN** the bundle is validated
- **THEN** validation SHALL FAIL naming the missing fields.

### Requirement: named classifier per decision
<!-- id: CATEGORIES-AND-ACTIONS-02 -->

Every filtering decision SHALL record classifier provider, model, version, and runtime where applicable. A decision lacking classifier identity SHALL fail envelope validation.

#### Scenario: unnamed model

- **GIVEN** a decision emitted without model version
- **WHEN** the envelope is validated
- **THEN** it SHALL be rejected.

### Requirement: conservative boundary defaults
<!-- id: CATEGORIES-AND-ACTIONS-03 -->

At send, commit, and publish boundaries, sub-threshold or errored classification SHALL default to escalate or block per category policy, never silent allow.

#### Scenario: classifier error at send

- **GIVEN** the classifier times out while evaluating an outbound message
- **WHEN** mediation decides
- **THEN** the send SHALL be held for escalation.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `CATEGORIES-AND-ACTIONS-01` (bundle-declared categories) | **EXERCISED** | `mcp-server/internal/guardrails/content_filter_categories.go`, `mcp-server/internal/guardrails/content_filter_config.go`, `mcp-server/internal/guardrails/content_filter_policy.go` | `mcp-server/internal/guardrails/content_filter_categories_test.go` — a declared category with no corpus or failure-mode statement is refused naming both fields, an empty action set and a duplicate declaration are refused, a policy may not select an undeclared category or an action its declaration disallows, and the loader refuses the incomplete block |
| `CATEGORIES-AND-ACTIONS-02` (named classifier per decision) | **EXERCISED** | `mcp-server/internal/evidence/verify.go`, `mcp-server/internal/mcp/evidence_wiring.go` | `mcp-server/internal/evidence/run04_completeness_test.go`, `mcp-server/internal/mcp/run04_binding_test.go` |
| `CATEGORIES-AND-ACTIONS-03` (conservative boundary defaults) | **EXERCISED** | `mcp-server/internal/guardrails/content_filter.go` | `mcp-server/internal/guardrails/content_filter_test.go` |
