# CI Environment Parity Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

CI uses both GitHub-hosted and administrator-selected runners, while local validation uses separate commands. A source-level selector check does not prove runner assignment, and a passing subset must not be reported as full environment parity.

## Requirements

### Requirement: Deterministic CI gates have an explicit environment parity contract
<!-- id: CI-ENVIRONMENT-PARITY-01 -->

The repository SHALL map each deterministic workflow gate to a local command and to its hosted and self-hosted execution. The mapping SHALL state prerequisites, versions, event-specific behavior, and output differences. Missing or skipped checks SHALL NOT be represented as successful parity.

#### Scenario: Full deterministic parity report

- **WHEN** a supported CI environment runs the required validation suite
- **THEN** the receipt identifies every required gate, its command, environment, tool versions, result, and any explicitly unavailable prerequisite

#### Scenario: Named security jobs select the same tests in three environments

- **WHEN** the named Team Validation security checks run from the same source revision locally, on a default GitHub-hosted runner, and on the configured CI-HOST-A pool
- **THEN** the comparison identifies each job, Go package, test and subtest, confirms that their outcomes match, and links both CI environments to their runner evidence
- **AND** a missing job, empty test selection, skipped test, cached package result, failed check, or mismatched test identity prevents a passing parity result

#### Scenario: GitHub-only evidence

- **WHEN** a check depends on GitHub events, PR comments, Actions artifacts, repository variables, branch settings, release publication, or remote-runner attestations
- **THEN** local validation labels it GitHub-only and does not create a substitute green result

### Requirement: Runner selection is verified with missing and configured variables
<!-- id: CI-ENVIRONMENT-PARITY-02 -->

Jobs SHALL use `CI_RUNNER_LABELS` with an `ubuntu-latest` default and guard private runners before assignment. Qualification SHALL verify actual hosted and configured runner placement, evaluate owner and consumer fork guards offline, and retain evidence from a live consumer fork event.

#### Scenario: Variable absent

- **WHEN** a workflow job uses the approved selector and `CI_RUNNER_LABELS` is unset
- **THEN** GitHub assigns a GitHub-hosted `ubuntu-latest` runner and the receipt identifies the hosted environment

#### Scenario: Trusted runner configured

- **WHEN** an administrator configures the approved runner-label JSON for trusted repository workflows
- **THEN** the job uses the selected runner and its receipt identifies the actual registered runner

#### Scenario: Synthetic foreign-head guard evaluation

- **WHEN** the regression evaluates each affected job with synthetic same-repository and fork-origin pull-request payloads
- **THEN** the foreign-head job is ineligible before private-runner assignment, while the same-repository PR and trusted direct-push jobs remain eligible
- **AND** the receipt identifies the offline fixture and does not claim a live fork event or execute pull-request code

#### Scenario: Manual-only worker caller

- **WHEN** a reusable worker caller is restricted to `workflow_dispatch` and a pull request triggers its workflow
- **THEN** the caller remains ineligible for both same-repository and foreign-head pull requests, and the actual worker runs only on the declared manual event

#### Scenario: Consumer fork event

- **WHEN** a consumer enables the workflows and a real fork-origin pull request triggers them
- **THEN** every affected private job is skipped before runner assignment
- **AND** the receipt identifies the consumer configuration and event, without executing pull-request code on a private runner

### Requirement: Synthetic isolation tests do not depend on host Docker access
<!-- id: CI-ENVIRONMENT-PARITY-03 -->

Synthetic context and filtering checks SHALL run in unique disposable paths on LAB-HOST-3, LAB-HOST-4, and LAB-HOST-5 without mounting host engine sockets, using privileged execution, changing runner services, or sharing mutable fixture paths. Receipts SHALL distinguish context-transport tests from engine builds.

#### Scenario: Synthetic context boundary check

- **WHEN** the synthetic isolation suite runs on one of LAB-HOST-3, LAB-HOST-4, or LAB-HOST-5
- **THEN** it verifies excluded and required paths using benign fixture files, reports the host and test identifier, and leaves unrelated runner state unchanged

#### Scenario: No host daemon

- **WHEN** the test runs in an environment without a Docker daemon
- **THEN** the synthetic transport check can complete without a daemon, but no image build or runtime acceptance is claimed

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `CI-ENVIRONMENT-PARITY-01` (Deterministic CI gates have an explicit environment parity contract) | **EXERCISED** | `scripts/run_local_ci.sh` | `tests/test_run_local_security_credential_issuance.py` |
| `CI-ENVIRONMENT-PARITY-02` (Runner selection is verified with missing and configured variables) | **EXERCISED** | `.github/workflows/team-validation.yml`, `scripts/check_runner_isolation.py` | `scripts/test_check_runner_isolation.py` |
| `CI-ENVIRONMENT-PARITY-03` (Synthetic isolation tests do not depend on host Docker access) | **EXERCISED** | `.github/workflows/team-validation.yml`, `scripts/run_local_ci.sh` | `scripts/test_check_runner_isolation.py`, `tests/test_mcp_docker_context.py` |
