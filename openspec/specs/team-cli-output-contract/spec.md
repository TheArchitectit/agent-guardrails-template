# team-cli-output-contract Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Advertised Team CLI output modes must be executable: supported JSON modes emit parseable results, diagnostics stay separate, and unsupported formats are rejected before effects (derived from `proposal.md`; the delta carried no Purpose).

## Requirements

### Requirement: Advertised Team CLI output is executable
<!-- id: TEAM-CLI-OUTPUT-CONTRACT-01 -->

The Team CLI SHALL expose the supported output modes for each command. Supported JSON commands SHALL emit one parseable JSON result on stdout and preserve documented result fields. The CLI SHALL route diagnostics separately and reject an unsupported format before the operation starts.

#### Scenario: Status JSON mode

- **WHEN** a caller requests JSON status with a selected phase or with all phases
- **THEN** the installed command returns a JSON document with the matching phase and progress data.

#### Scenario: Existing output remains usable

- **WHEN** a caller requests a supported text or JSON format
- **THEN** the command returns the documented output and preserves the relevant existing fields.

#### Scenario: Unsupported output stops before effects

- **WHEN** a caller requests an unsupported mode for an operation with side effects
- **THEN** the CLI exits with an actionable diagnostic and the operation leaves team state untouched.

## Requirement Closure

Published 2026-12-04 from
[`changes/reconcile-team-cli-output-contract/specs/team-cli-output-contract/spec.md`](../../changes/archive/2026-12-04-reconcile-team-cli-output-contract/specs/team-cli-output-contract/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Advertised Team CLI output is executable` | **EXERCISED** | `cmd/team-cli/main.go` (status JSON serialization, query/history JSON dispatch, pre-run format rejection) | `bash tests/regression/test_team_cli_output_contract.sh` **PASS** 2026-12-04 (installed prefix, per-phase/all-phase status JSON, text + JSON controls, pre-effect rejection); `python3 scripts/test_team_cli_status_output.py` (4 tests OK); `bash tests/regression/test_team_cli_backend_distribution.sh` **PASS**. Scope note: additional per-command serializers beyond status/query/history remain open (task 1.2) |
