# mcp-image-codex-client-acceptance Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

The Docker CLI context transport fixture verifies which files the client sends. It does not prove that the production MCP Dockerfile builds a runnable image or that Codex can speak MCP to that image.

## Requirements

### Requirement: Production MCP image is built and inspected as an image
<!-- id: MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-01 -->

Qualification SHALL build the production `mcp-server/deploy/Dockerfile` from a pinned source commit with a unique disposable tag and record the resulting image digest, source revision, and engine/tool versions. Context-transport success alone SHALL NOT satisfy this requirement.

#### Scenario: Reproducible image build

- **WHEN** the production Dockerfile is built in an approved disposable engine
- **THEN** the build succeeds from the reviewed source revision and the receipt records the immutable image digest and build inputs

#### Scenario: Build failure or unavailable engine

- **WHEN** a supported environment cannot build the image or lacks an explicitly required engine
- **THEN** the result is reported as failed or unavailable with the concrete prerequisite, never as an image-build pass

### Requirement: Actual Codex client validates MCP protocol behavior against the built image
<!-- id: MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-02 -->

The built MCP image SHALL be exercised by an actual Codex MCP client over the supported transport. Acceptance SHALL verify successful MCP initialization, tool enumeration, and one benign tool invocation, and SHALL retain a redacted receipt tied to the exact image digest and client version.

#### Scenario: Initialize, list, and call

- **WHEN** Codex connects to the built image using the supported MCP configuration
- **THEN** initialization negotiates a supported protocol version, `tools/list` returns the expected tool inventory, and one non-mutating `tools/call` returns its expected bounded result

#### Scenario: Client or protocol incompatibility

- **WHEN** initialization, tool listing, or the selected call fails or returns an incompatible result
- **THEN** acceptance fails with the failing stage and client/image identities recorded; a transport-only test does not override the failure

#### Scenario: Redacted evidence

- **WHEN** an acceptance receipt is stored
- **THEN** it includes source commit, image digest, Codex version, protocol version, tool name, result summary, environment, and exit status without credentials or secret-bearing transcript content

### Requirement: Candidate builds run deterministic MCP acceptance without model usage
<!-- id: MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-03 -->

The build workflow SHALL associate deterministic real-image MCP protocol acceptance with the exact candidate source and image digest. It SHALL report whether acceptance passed, failed, was skipped, or could not run, and SHALL NOT substitute a source-only or context-transport result. Unattended builds SHALL NOT invoke a model-backed Codex session. Actual Codex acceptance SHALL be available on demand and reported separately.

#### Scenario: Candidate image is built

- **WHEN** a candidate image is built for a reviewed source revision
- **THEN** its workflow records deterministic MCP initialization, tool enumeration and benign tool-call results tied to that exact revision and image digest, without a model invocation

#### Scenario: Codex acceptance is requested

- **WHEN** an operator explicitly runs an on-demand Codex client test against the isolated image
- **THEN** its result is recorded separately with the same source and image identities; unattended builds identify the model-backed test as intentionally not run

#### Scenario: Acceptance prerequisites are unavailable

- **WHEN** the image engine or isolated test host is unavailable
- **THEN** the workflow visibly reports the missing prerequisite and does not report real-image protocol acceptance as passed

#### Scenario: Trusted execution boundary

- **WHEN** acceptance uses a private host or worker
- **THEN** access is scoped to trusted execution, and the workflow does not expose a host engine socket or private-host credential to untrusted pull-request code

#### Scenario: A CI-HOST-A job submits an eligible build to LAB-HOST-5

- **WHEN** GitHub creates a branch or tag push build, a same-repository pull request build, or a manual run of the lab workflow
- **THEN** the CI-HOST-A job identifies its assigned runner, resolves the configured worker service, submits the event SHA, and verifies a signed LAB-HOST-5 receipt bound to the repository, check, run and attempt
- **AND** the guest checks out the push commit or pull request merge commit, starts the built image with synthetic data, and is destroyed before the worker signs a passing receipt

#### Scenario: Missing lab configuration or a fork pull request

- **WHEN** an eligible lab build lacks its worker configuration or cannot obtain valid evidence
- **THEN** its acceptance check fails
- **WHEN** a fork pull request triggers the workflow
- **THEN** the private job is skipped before runner assignment

#### Scenario: Retry after a transport interruption

- **WHEN** the same job requests the same SHA again in the same run attempt
- **THEN** the worker serves its recorded state or signed receipt and starts at most one VM for that attempt

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-01` (Production MCP image is built and inspected as an image) | **WIRED** | `scripts/run_mcp_image_codex_harness.sh`, `mcp-server/deploy/Dockerfile` | the harness builds and inspects the production image from a pinned revision; no Docker engine is available on this host, so the build receipt is NOT_RUN (host-gated). Clears with: an approved disposable rootless Podman/Docker engine (the harness refuses rootful) on a clean worktree, running the image harness with a receipt path outside the repository. Owner: MCP build maintainers (`TPL-33`). |
| `MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-02` (Actual Codex client validates MCP protocol behavior against the built ) | **WIRED** | `scripts/codex_mcp_runtime_smoke.sh` | the smoke script drives an actual Codex MCP client; no Codex client or built image exists on this host, so the acceptance is NOT_RUN (host-gated). Clears with: the image digest from `MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-01` plus an installed Codex client on an authorized host, running the Codex runtime smoke entry point to a redacted receipt. Owner: MCP/client integration owners (`RUN-03`). |
| `MCP-IMAGE-CODEX-CLIENT-ACCEPTANCE-03` (Candidate builds run deterministic MCP acceptance without model usage) | **WIRED** | `scripts/run_mcp_image_codex_harness.sh`, `scripts/codex_mcp_runtime_smoke.sh` | the harness reports passed/failed/skipped/could-not-run and refuses a context-transport substitute; the workflow association is NOT_RUN here (no engine, no lab host). The harness's own fail-closed argument and prerequisite guards are exercised on this host by its entrypoint regression, which is not the requirement's image build and so does not close this cell. Clears with: a lab workflow run on the CI-HOST-A→LAB-HOST-5 path (engine + signed receipt) for a candidate revision. Owner: Template and AIGGP CI owners (`TPL-37`). |
