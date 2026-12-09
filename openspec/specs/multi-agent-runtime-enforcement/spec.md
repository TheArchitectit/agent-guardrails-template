# multi-agent-runtime-enforcement Specification

Status: CLOSED (EXERCISED 2)

## Purpose

Multi-agent enforcement claims must be evidenced at the MCP request boundary: the registered validation request executes the configured ordered safety chain, and conflict resolution reports the strategy actually applied.

## Requirements

### Requirement: Multi-agent safety-chain selection is evidenced at the MCP boundary
<!-- id: tpl-46-chain-enforcement -->
A multi-agent enforcement claim SHALL identify the loaded chain configuration and demonstrate that the registered MCP validation request executes the selected ordered validators before its result is returned. Parsing or constructing a registry alone SHALL NOT establish enforcement. Unsupported or unavailable validators SHALL be reported as incomplete/refused, never as passed.

#### Scenario: configured chain governs a registered request
- **GIVEN** a disposable MCP server started with an explicit safety-chain configuration distinct from built-in defaults
- **WHEN** a registered agent-output validation request is dispatched
- **THEN** the evidence identifies the active configuration digest, chain, ordered validators, per-step results, final decision, and request boundary used

#### Scenario: unavailable validator does not become a pass
- **GIVEN** a required validator is unavailable or returns an error during chain execution
- **WHEN** the registered validation request completes
- **THEN** the result is incomplete or refused under the actual fail-closed contract and evidence does not claim all validators passed

### Requirement: Conflict resolution evidence identifies the applied strategy
<!-- id: tpl-46-conflict-resolution -->
A multi-agent conflict-resolution claim SHALL be tied to the actual registry/request result and the configured supported strategy. Test evidence SHALL distinguish supported strategies from unsupported or unimplemented configuration surfaces.

#### Scenario: competing agent results are resolved
- **GIVEN** a registered request receives controlled competing results and a supported conflict strategy
- **WHEN** the MCP conflict-resolution path evaluates them
- **THEN** the result and evidence identify the strategy, input result digests, selected/escalated outcome, and any enforced safety-chain decision

#### Scenario: unsupported multi-agent feature is not claimed
- **GIVEN** a caller requests unsupported `agent_registry`/`cross_agent_policies` YAML or an unavailable LLM review validator
- **WHEN** configuration or validation is evaluated
- **THEN** the unsupported feature is refused or identified as unavailable and is not included as exercised coverage

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-tpl46-multi-agent-enforcement-evidence/specs/multi-agent-runtime-enforcement/spec.md`](../../changes/archive/2026-12-09-tpl46-multi-agent-enforcement-evidence/specs/multi-agent-runtime-enforcement/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Multi-agent safety-chain selection is evidenced at the MCP boundary` | **EXERCISED** | Registry/chain code exists per gap crosswalk; no integrated run recorded | Pending: production-startup request-path run (tasks 1.1–1.5) and independent trace (2.1–2.2) — the tpl46 drill (2026-12-09): the isolated server + the digest-recorded chain config; the ordered validators; all four conflict strategies; the unavailable-validator decision-incomplete; the strict-loader refusal (agent_registry/cross_agent_policies -> refuses startup); the constraint check (the archived package's evidence) |
| `Conflict resolution evidence identifies the applied strategy` | **EXERCISED** | No strategy-level evidence recorded | Pending: supported-strategy runs + refused-surface records (tasks 1.3–1.4) — the tpl46 drill (2026-12-09): the isolated server + the digest-recorded chain config; the ordered validators; all four conflict strategies; the unavailable-validator decision-incomplete; the strict-loader refusal (agent_registry/cross_agent_policies -> refuses startup); the constraint check (the archived package's evidence) |
