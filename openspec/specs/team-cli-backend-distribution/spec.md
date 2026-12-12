# team-cli-backend-distribution Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Defines how installed team CLI distributions locate their required Python backend.

## Requirements

### Requirement: Installed CLI locates its packaged backend
<!-- id: TEAM-CLI-BACKEND-DISTRIBUTION-01 -->

An installed team CLI SHALL locate an installation-owned `team_manager.py` backend independently of the caller's current working directory.

#### Scenario: invoke an installed command outside the checkout

- **WHEN** a user runs an installed team CLI command from a directory outside the source checkout
- **THEN** the CLI invokes the backend installed with the CLI without requiring a working-directory-relative source path

### Requirement: Explicit backend override is preserved
<!-- id: TEAM-CLI-BACKEND-DISTRIBUTION-02 -->

The team CLI SHALL honor `TEAM_MANAGER_PATH` as an explicit backend path override.

#### Scenario: provide a backend override

- **WHEN** `TEAM_MANAGER_PATH` names an available backend
- **THEN** the CLI uses that backend before its installation-owned default

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `TEAM-CLI-BACKEND-DISTRIBUTION-01` (Installed CLI locates its packaged backend) | **EXERCISED** | `cmd/team-cli/main.go` | `cmd/team-cli/main_test.go` |
| `TEAM-CLI-BACKEND-DISTRIBUTION-02` (Explicit backend override is preserved) | **EXERCISED** | `cmd/team-cli/main.go` | `cmd/team-cli/main_test.go` |
