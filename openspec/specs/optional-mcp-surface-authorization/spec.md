# optional-mcp-surface-authorization Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

The optional Vision dispatch runs ahead of the common MCP authorization and decision audit. Vision REST has its own registration group. An adopter needs a verified decision boundary for every enabled path.

## Requirements

### Requirement: Enabled optional tools use the registered authorization and audit boundary
<!-- id: OPTIONAL-MCP-SURFACE-AUTHORIZATION-01 -->
Every enabled optional operation SHALL pass the same trusted caller, scope, role and resource authorization and redacted decision-audit contract as other operations before reading scoped data, calling a provider, or causing a mutation. The supported profile SHALL keep optional operations disabled by default.

#### Scenario: Authorized optional operation
- **WHEN** an enabled optional operation is called with the required server-resolved authority
- **THEN** the common decision permits the correct operation and records a redacted outcome

#### Scenario: Denied optional operation
- **WHEN** authority, resource scope or policy is missing or mismatched
- **THEN** the operation is denied before data access, provider invocation or mutation and a bounded denial is recorded

#### Scenario: Disabled optional operation
- **WHEN** the selected profile disables the optional surface
- **THEN** the surface is absent from discovery and its routes cannot execute

## Requirement Closure

Published 2026-12-04 from
[`changes/tpl52-enforce-optional-surface-authorization/specs/optional-mcp-surface-authorization/spec.md`](../../changes/archive/2026-12-04-tpl52-enforce-optional-surface-authorization/specs/optional-mcp-surface-authorization/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Enabled optional tools use the registered authorization and audit boundary` | **EXERCISED** | Per-operation authorization + decision audit reused before optional handlers; disabled-by-default exposure preserved (tasks 1.1–1.2) | `bash tests/regression/test_optional_vision_authorization.sh` PASS 2026-12-04 (`internal/auth`, `internal/web`, `internal/mcp` Go tests); acceptance matrix in [evidence.md](../../changes/archive/2026-12-04-tpl52-enforce-optional-surface-authorization/evidence.md) |
