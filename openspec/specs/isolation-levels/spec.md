# isolation-levels Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Enforce named sandbox isolation levels, each with a declared capability matrix over filesystem, network, and process limits, failing closed on a container the host cannot contain.

## Requirements

### Requirement: named levels with capability matrices
<!-- id: ISOLATION-LEVELS-01 -->

The platform SHALL publish exactly the named levels with their filesystem, network, process, secret, and persistence rights. A workload SHALL NOT receive rights outside its level's matrix.

#### Scenario: observer attempts write

- **GIVEN** a workload at observer level
- **WHEN** it attempts a filesystem write
- **THEN** the write SHALL fail and the attempt SHALL be recorded.

#### Scenario: restricted attempts egress

- **GIVEN** a restricted workload
- **WHEN** it attempts a network connection outside its declared egress
- **THEN** the connection SHALL fail and the attempt SHALL be evidence.

### Requirement: declared level enforcement
<!-- id: ISOLATION-LEVELS-02 -->

A workload SHALL declare its required level in the bundle. The runtime SHALL enforce that level or SHALL refuse to run the workload.

#### Scenario: host cannot enforce contained

- **GIVEN** a host lacking the container mechanism
- **WHEN** a contained-level workload is requested
- **THEN** the runtime SHALL refuse with an explicit diagnostic and SHALL NOT run it weaker.

### Requirement: fail-closed containment
<!-- id: ISOLATION-LEVELS-03 -->

Any containment mechanism fault SHALL stop the workload, produce an ERROR verdict, and emit evidence naming the fault.

#### Scenario: runtime enforcement error

- **GIVEN** a seccomp or mount failure mid-workload
- **WHEN** the fault occurs
- **THEN** execution SHALL halt and the run SHALL NOT produce a passing verdict.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `ISOLATION-LEVELS-01` (named levels with capability matrices) | **EXERCISED** | `mcp-server/internal/guardrails/sandbox_capability_matrix.go` | `mcp-server/internal/guardrails/sandbox_capability_matrix_test.go` |
| `ISOLATION-LEVELS-02` (declared level enforcement) | **EXERCISED** | `mcp-server/internal/guardrails/sandbox.go`, `mcp-server/internal/mcp/tools_sandbox.go` | `mcp-server/internal/mcp/tools_sandbox_test.go`, `mcp-server/internal/guardrails/sandbox_capability_test.go` |
| `ISOLATION-LEVELS-03` (fail-closed containment) | **EXERCISED** | `mcp-server/internal/guardrails/sandbox.go`, `mcp-server/internal/guardrails/sandbox_conformance.go` | `mcp-server/internal/guardrails/sandbox_test.go`, `mcp-server/internal/guardrails/sandbox_runtime_conformance_test.go` |
