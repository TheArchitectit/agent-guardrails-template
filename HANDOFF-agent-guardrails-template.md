# HANDOFF — Agent Guardrails Template

> **Project:** `agent-guardrails-template` · **Default branch:** `main`
> **Current source reviewed:** `a445b55715f5ca5d90ea8b3100bf832c048fe000`
> **Start here:** [generated OpenSpec index](openspec/INDEX.md),
> [business-readiness gap analysis](docs/enterprise/business-readiness-gap-analysis.md),
> and its [qualification plan](docs/sprints/plans/business-readiness-qualification.md).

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
  failure. The earlier [December 2 receipts](openspec/changes/qualify-ci-environment-and-mcp-client/evidence-2026-12-02-owner-push.md)
  cover `afc1d48` and are historical for the newer source.
- Business/production readiness is not established. A bounded engineering
  evaluation or isolated staging qualification may proceed under its owner's
  scope. Customer identity, data, release, service, legal, privacy, support,
  recovery, and production decisions remain adopter-owned.

## Active qualification route

The new [business-readiness OpenSpec change](openspec/changes/assess-business-readiness/proposal.md)
defines revision-bound claims, unresolved-owner handoffs, and a fail-closed
readiness disposition. Its acceptance cases are still `NOT_RUN`; an
independent reviewer must replay them. Do not treat this planning package as
business acceptance.

Use the existing workstream plans for execution:

- [Deployment and operations](docs/sprints/plans/active-deployment-operations.md)
- [Runtime evidence](docs/sprints/plans/active-runtime-evidence.md)
- [Platform/client compatibility](docs/sprints/plans/active-platform-compatibility.md)
- [Release and toolchain](docs/sprints/plans/active-release-and-toolchain.md)
- [CI environment and MCP-client qualification](openspec/changes/qualify-ci-environment-and-mcp-client/tasks.md)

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
