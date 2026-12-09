# HANDOFF — Agent Guardrails Template

> **Project:** `agent-guardrails-template` · **Default branch:** `main`
> **Current source reviewed:** fresh `main@5f17ecc445fc96e0113c34b98e107e2e8aecfb56` (tree `3a276510d578a1e305c934ef0fa97b5cd992fb4e`); prior CI details below are historical and source-specific.
> **Start here:** [generated OpenSpec index](openspec/INDEX.md),
> [business-readiness gap analysis](docs/enterprise/business-readiness-gap-analysis.md),
> and its [qualification plan](docs/sprints/plans/business-readiness-qualification.md). See the [2026-12-05 first-sprint replay](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-05-local-lab.md) for the actual bounded result and remaining Codex-host work.
> **Cheaper-agent pickup:** start with the bounded [synthetic credential revocation boundary task](docs/handoffs/mcp-revocation-boundary-2026-12-05.md). It is engineering evidence only; it cannot close the Codex retrieval outcomes.

## Current state

- The project is an active engineering repository, not a finished security
  product. See the [source-verified platform baseline](docs/platform-current-state.md)
  and [README scope statement](README.md#current-status).
- OpenSpec index at this candidate: 68 canonical specifications (24 CLOSED,
  2 PARTIAL, 15 OPEN, 27 UNKNOWN), 25 active proposals, 40 archived changes.
  Use the generated index for the current per-capability status.
- Current native push Actions results for `a445b55`: eight workflows passed;
  [Release Coverage](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817115)
  failed because `main` (`a445b55`) is newer than the `v3.8.19` tag
  (`afc1d48`). This is a tag/source mismatch, not a test-suite assertion
  failure. The earlier [December 2 receipts](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-02-owner-push.md)
  cover `afc1d48` and are historical for the newer source.
- Business/production readiness is not established. A bounded engineering
  evaluation or isolated staging qualification may proceed under its owner's
  scope. Customer identity, data, release, service, legal, privacy, support,
  recovery, and production decisions remain adopter-owned.

## Active qualification route

The [business-readiness OpenSpec change](openspec/changes/archive/2026-12-09-assess-business-readiness/proposal.md)
defines revision-bound claims, unresolved-owner handoffs, and a fail-closed
readiness disposition. Its five prepared document-contract cases were manually
replayed by an independent portfolio reviewer on 2026-12-05 and all five
passed their bounded expected disposition; see the [case record](openspec/changes/archive/2026-12-09-assess-business-readiness/acceptance-record.md).
The replay is tied to the `a445b557` record baseline and is not runtime or
adopter acceptance. The broader source/catalog review remains open, and the
current integrated Codex outcomes remain `NOT_RUN`. Do not treat this planning
package as business acceptance.

Use the existing workstream plans for execution:

- [Deployment and operations](docs/sprints/plans/active-deployment-operations.md)
- [Runtime evidence](docs/sprints/plans/active-runtime-evidence.md)
- [Platform/client compatibility](docs/sprints/plans/active-platform-compatibility.md)
- [Release and toolchain](docs/sprints/plans/active-release-and-toolchain.md)
- [CI environment and MCP-client qualification](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/tasks.md)

The CI/MCP package is the producer-side evidence source. The separate
`guardrails-ci-qualification` project is the witness-side dependency; its
owner makes its own qualification claims. A project-owned CI run does not
replace a consumer's protected-branch, runtime, or production acceptance.

## Identity and layout

| Field | Value |
|---|---|
| Remote | `git@github.com:TheArchitectit/agent-guardrails-template.git` |
| Default branch | `main` |
| Current product tag | `v3.8.19` at `afc1d481b0a98c60716e3e1510432c536c410b9d` |
| Main source at review | `a445b55715f5ca5d90ea8b3100bf832c048fe000` |

This repository contains the Go MCP/REST service, Python team manager, Go CLI
wrapper, client integrations, policy material, docs, and workflows. The
generated OpenSpec index is maintained at `openspec/INDEX.md`; active change
tasks are under `openspec/changes/`; sprint routing is under
`docs/sprints/plans/`.

## Verification entry points

Follow current prerequisites and commands in
[`docs/ci/local-validation.md`](docs/ci/local-validation.md) and
[`docs/ci/workflows.md`](docs/ci/workflows.md). The Go server's module tests
are run from `mcp-server/` with `go test ./...`; repository-wide validation
uses the documented local CI entry point. A historical green suite or CI run
does not prove a later revision.

## Internal lab profile and first-sprint replay — 2026-12-05

- Fresh source: `main@5f17ecc445fc96e0113c34b98e107e2e8aecfb56`, tree
  `3a276510d578a1e305c934ef0fa97b5cd992fb4e`.
- **Approved internal S0 profile:** on 2026-12-05 the internal lab scope owner
  approved one operator using Codex to answer one synthetic runbook question
  through read-only retrieval and the controlled Gateway provider. Data class is
  synthetic only; customer, personal, operationally sensitive data and real user
  identities are excluded. Tool/write effects are out of scope; external spend
  is capped at $0; stop at any time. The selected server test environment was
  the disposable local rootless Podman MCP image/protocol harness; it is not a
  Codex host run. The disposable test identity is synthetic. Owner role is the
  internal lab scope owner (no personal name recorded); no on-call. If a later
  live request fails, stop, delete disposable copies and keep only a redacted
  receipt in chat. One integrated session is capped at 30 minutes from its first
  live request. Required outcomes are cited supported answer, abstention without
  evidence, and denial after revocation. Those outcomes are still NOT_RUN: a
  temporary loopback profile was checked without a request, but no reachable
  controlled Gateway Responses upstream with a tested function-call path is
  configured. Evidence sources and synthetic identity setup remain open.
  This is internal test authorization only, not customer acceptance, service
  commitment, production authorization or permission for other external effects.
- **Passed engineering evidence:** the no-model rootless image harness built
  and ran the MCP server from the exact source above, applied 19 migrations,
  negotiated MCP initialize, listed tools, and called the read-only
  `guardrail_advisor_list` tool; it returned the expected count of 9.
  Image manifest digest:
  `sha256:099653829359e91e511726498ccc4fa824d8bc5d722d79db54199a3c975971ba`.
  The full Go module suite also passed with exit 0 on this source using a
  disposable Go 1.26.11 image. The repository wrapper remains blocked before
  execution by host Go 1.23.4 and govulncheck 1.8.0 instead of its pinned
  requirements. Detailed receipt and gate limits:
  [local lab evidence](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-05-local-lab.md).
  The harness recorded `codex=not-run`; its uniquely
  named containers/network and temporary credentials were removed on exit.
- **Host boundary:** this is server/image/MCP protocol evidence. It is not a
  Codex host session, document retrieval, cited answer, abstention, revocation
  denial, or host-side policy block. The repository provides
  `scripts/codex_mcp_runtime_smoke.sh`, but its actual Codex call is
  model-backed and must use the approved zero-cost controlled provider.
- **Codex provider contract check:** the installed Codex CLI is `0.171.0-alpha.13.2`.
  OpenAI's current [Codex configuration reference](https://developers.openai.com/ja-JP/docs/config-file/config-reference) supports custom
  `model_providers.<id>.base_url` and `wire_api="responses"`; `responses` is the
  documented supported wire API. I created an isolated temporary `CODEX_HOME`
  profile for a loopback controlled Gateway URL and ran local CLI catalog/MCP
  commands successfully without sending an inference request. The command
  options do not support `--strict-config`, so this is profile-load evidence,
  not a live endpoint compatibility test. No custom provider is configured in
  the normal Codex profile, and the local Ollama service is not running. The
  temporary profile pointed at an unused loopback URL and was removed after
  validation; no model request was sent.
- **Gateway compatibility boundary:** Gateway has a `/v1/responses` endpoint,
  Responses input/tool parsing, and Responses SSE text lifecycle code. The
  recorded end-to-end Gateway fixture exercised `/v1/chat/completions`, not a
  Codex `/v1/responses` tool turn. Existing Responses tests cover basic
  request/response and text streaming; the response stream encoder currently
  emits message text deltas and has no outbound function-call event mapping.
  Therefore no evidence yet shows that the selected upstream can return the
  function call Codex needs to invoke MCP retrieval. The Codex smoke remains
  `NOT_RUN`; Copilot's `.vscode/mcp.json` and OpenCode carriers are separate
  client surfaces.
- **Still open:** provide a controlled upstream with a tested Codex Responses
  function-call path, then replay the synthetic source question, no-evidence
  abstention, and revocation-deny cases within the approved single-session
  window. The client/CI administrator and service owner retain their own
  acceptance decisions; customer/service commitments remain open. No live
  system or protected consumer workflow was changed.
