# Sandbox Isolation Levels

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Define and enforce explicit sandbox isolation levels with capability matrices covering filesystem mounts, network egress, process limits, and runtime boundaries, refusing execution when the requested or policy-declared level cannot be established.

## Requirements

### Requirement: named levels with capability matrices
<!-- id: SANDBOX-ISOLATION-LEVELS-01 -->

The specification SHALL define four isolation levels (observer, restricted, contained, ephemeral), each with an explicit capability matrix covering filesystem, network, process, secrets, and state persistence.

#### Scenario: bundle references a level

- **GIVEN** a policy bundle assigning an isolation level to a workload class
- **WHEN** the bundle is validated
- **THEN** the level name resolves to its canonical capability matrix and unknown level names are rejected.

### Requirement: declared level enforcement
<!-- id: SANDBOX-ISOLATION-LEVELS-02 -->

The runtime SHALL enforce the workload's declared isolation level or refuse execution. Silent downgrade to a weaker level SHALL NOT occur.

#### Scenario: host cannot provide required level

- **GIVEN** a workload requiring `contained` or `ephemeral` isolation and a host lacking the required container or namespace capability
- **WHEN** the workload is scheduled
- **THEN** execution is refused and an ERROR evidence envelope is emitted naming the missing capability.

### Requirement: fail-closed containment
<!-- id: SANDBOX-ISOLATION-LEVELS-03 -->

Any containment fault or boundary violation during execution SHALL terminate the workload, emit an ERROR evidence envelope, and prevent a PASS verdict.

#### Scenario: containment fault mid-run

- **GIVEN** a running workload whose container or namespace isolation faults
- **WHEN** the runtime detects the fault
- **THEN** the workload is terminated and the resulting verdict is ERROR with fault evidence attached.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `SANDBOX-ISOLATION-LEVELS-01` (named levels with capability matrices) | **EXERCISED** | `mcp-server/internal/guardrails/sandbox_capability_matrix.go` | `mcp-server/internal/guardrails/sandbox_capability_matrix_test.go` |
| `SANDBOX-ISOLATION-LEVELS-02` (declared level enforcement) | **EXERCISED** | `mcp-server/internal/guardrails/sandbox.go`, `mcp-server/internal/mcp/tools_sandbox.go` | `mcp-server/internal/mcp/tools_sandbox_test.go`, `mcp-server/internal/guardrails/sandbox_capability_test.go` |
| `SANDBOX-ISOLATION-LEVELS-03` (fail-closed containment) | **EXERCISED** | `mcp-server/internal/guardrails/sandbox.go`, `mcp-server/internal/guardrails/sandbox_mounts.go` | `mcp-server/internal/guardrails/sandbox_test.go`, `mcp-server/internal/guardrails/sandbox_limits_test.go` |
