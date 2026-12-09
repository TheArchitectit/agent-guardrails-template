# Successor task: prove the synthetic credential revocation boundary

**Role:** one low-cost Go/MCP evidence engineer. **Starting source:**
`origin/main` at `b94a3b9a70e0b2630ea98e1dbc295592ea0558da` (tree
`6fc53c102cf4cc74cc638b412b9d15fde9cbc2cb`; both must be re-read at pickup).
Budget about 30–45 minutes of agent compute; this is not an owner-time
limit or service SLA. Work only with a disposable local test fixture. Do not
start a model-backed Codex request, use the user's/default provider, contact a
live service, touch production credentials, or create customer evidence.

## One task

Refresh the source-bound behavioral evidence for synthetic credential
revocation at the real Streamable HTTP MCP endpoint. This source already has
`TestLiveRevocationPropagationBound`, which proves an authorized call, reload,
and HTTP denial across the live MCP and REST test surfaces. Independently run
that test at the current source and strengthen the existing MCP case with an
explicit no-second-tool-effect assertion if it does not already prove that
outcome. The deliverable is the exact-source result and a behavioral assertion
that denial happens before another tool effect—not another registry-only
source review. Do not change production behavior in this ticket; if the
endpoint accepts the revoked key, retain the failing local test transcript and
name the responsible auth seam for a separate fix.

## Read first and run the smallest relevant tests

- [Repository routing](../../index-map.md), [CLAUDE.md](../../CLAUDE.md),
  [agent guardrails](../getting-started/agent-guardrails.md), and mandatory
  [pre-work regression checklist](../../.guardrails/pre-work-check.md).
- [Current lab boundary](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-05-local-lab.md)
  and [Codex/MCP acceptance spec](../../openspec/specs/mcp-image-codex-client-acceptance/spec.md).
- Read [the current revocation test](../../mcp-server/internal/mcp/streamable_http_revocation_test.go),
  [the real MCP auth middleware](../../mcp-server/internal/mcp/server.go), and
  [the prior local lab boundary](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-05-local-lab.md).
  The MCP test currently owns the `requireBearerWithRegistry` + real
  StreamableHTTP endpoint and shared `auth.Registry` reload path. Do not replace
  it with `Registry.Resolve` assertions or a copied authorizer.

Before editing, run the required regression check from the repository root:

```sh
python scripts/regression_check.py --all
```

First run the existing HTTP behavioral test from a clean checkout. If it
passes but the revoked-request no-effect assertion is absent, add that narrow
assertion to `TestLiveRevocationPropagationBound` in
`mcp-server/internal/mcp/streamable_http_revocation_test.go`. Its intended
case sequence is:

1. Through the actual `httptest` StreamableHTTP endpoint, call
   `guardrail_init_session` with the synthetic authorized key. Assert the
   successful JSON-RPC result and one expected in-memory session entry.
2. Reload the same registry omitting that credential, then send the same key
   to that same running endpoint. Assert HTTP 401 and that the session map does
   not grow after the denied request. Keep the separate REST result as a
   distinct surface observation, not as a substitute for the MCP assertion.
3. Preserve the unrelated still-valid key control and revocation-bound timing
   assertion already in the test. Keep key bytes in process memory only.

Run the focused behavioral case (substitute the final test name):

```sh
cd mcp-server
go test -race ./internal/mcp -run '^TestLiveRevocationPropagationBound$' -count=1 -v
```

Then run the surrounding auth/MCP package tests if the focused test passes:

```sh
go test -race ./internal/auth ./internal/mcp
```

Capture full command statuses and retain a redacted test output excerpt showing
the positive request, reload, negative response, no-second-effect assertion,
and measured propagation time. Add a short dated receipt under
`openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/` pinned to the tested
source SHA/tree; do not edit the existing December 5 lab receipt. Follow the repository's
[`docs/ci/local-validation.md`](../ci/local-validation.md) for toolchain
requirements. Do not run the rootless image or model-backed Codex harness for
this unit-level boundary check; it does not need a container, network, database,
or provider. Do not install or invoke paid providers.

## Expected evidence

- Positive control: before revocation, the same synthetic identity/key reaches
  the intended read-only MCP authorization path and receives the expected
  bounded result.
- Negative control: after revocation/reload at the real request seam, the same
  key receives HTTP 401 before tool execution; assert the in-memory session
  count does not increase and no tool success result is returned. Preserve the
  still-valid unrelated credential result.
- Keep secret values ephemeral and synthetic. Receipt records source SHA/tree,
  exact test name/command/status, boundary exercised, denial/result summary,
  and cleanup. Never store the key or raw transcript.
- If the behavioral case fails, report the actual HTTP status/body and whether
  the in-memory tool effect occurred; mark this engineering result `FAIL`,
  identify `requireBearerWithRegistry` / `Registry.Reload` as the owning seam
  implicated by the observed path, and do not patch production code within
  this ticket. If the test itself cannot run, retain the exact command/error
  as `NOT_RUN`; do not replace it with a source-only assertion.

## Stop conditions and claim limits

The source-bound lab evidence says the rootless image/MCP protocol harness
passed with no model, while the three approved integrated outcomes (cited
supported answer, abstention without evidence, denial after revocation) remain
`NOT_RUN`. A tested Responses function-call path from the controlled provider
is still missing. The 2026-12-05 internal approval permits a bounded synthetic
Codex lab only under its stated zero-spend/read-only/stop conditions; this
ticket does **not** begin that one-session 30-minute live-request window. A
unit or protocol test here is a prerequisite engineering result, not semantic
acceptance, customer approval, CI enforcement, or production readiness.

Do not edit deployment workflows, `CODEX_HOME`, user's Codex settings, Gateway,
branch protection, trust roots, release/tag settings, or external systems. If
the requested proof would need any of those, stop and report the dependency.

## Return payload

Send the lead the exact source SHA/tree, inspected authorization call chain,
changed paths (if any), test commands and exit statuses, positive and negative
observations, cleanup result, receipt path, and the remaining Codex Responses
integration blocker. Request an independent read-only test/evidence review.
Do not commit or push unless a later explicit task assigns that role.
