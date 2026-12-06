# MCP revocation boundary — no-second-effect assertion (2026-12-05)

Successor packet: `docs/handoffs/mcp-revocation-boundary-2026-12-05.md`.
Tested source: `3abd3e353ff8e37b317107ef05664eac6026ef49`
(tree `12fc5824ac5a80c0f114517e7bb08ecb97f93f4d`), read at pickup.

## What was exercised

`TestLiveRevocationPropagationBound` in
`mcp-server/internal/mcp/streamable_http_revocation_test.go` drives the real
`httptest` StreamableHTTP MCP endpoint through the production
`requireBearerWithRegistry` middleware and a live `auth.Registry` reload. The
credential bytes are synthetic and stay in process memory.

The existing test proved the authorized call, the atomic registry reload, the
HTTP 401 on the same running endpoint, and the sub-bound propagation time. It
did not assert that the denied request produced no tool effect. This receipt
covers that narrow strengthening:

- the pre-revocation call must leave exactly one in-memory session entry
  (`guardrail_init_session` → `registerSession`);
- after revocation, the same key's MCP request must return HTTP 401 with no
  JSON-RPC envelope at all (no result and no error body), so no tool success
  can be observed by the caller;
- the in-memory session map must not grow across the denied call, proving the
  denial happens before a second tool effect;
- the unrelated still-valid credential remains authenticated on both surfaces
  (403 scope-denied on the mutate route, not 401; still resolvable in the MCP
  registry).

## Commands and results

```sh
python3 scripts/regression_check.py --all
go test -race ./internal/mcp -run '^TestLiveRevocationPropagationBound$' -count=1 -v
go test -race ./internal/auth ./internal/mcp
```

| Command | Result |
| --- | --- |
| `regression_check.py --all` | PASS — "No potential regressions detected" |
| focused behavioral test | PASS — 1.459488 ms to denial on both paths (published bound 1m0s); 1 session before, 1 after the denied MCP call |
| `go test -race ./internal/auth ./internal/mcp` | PASS (`internal/auth` 1.062s, `internal/mcp` 8.058s) |

Redacted observations: the pre-revocation MCP call returned a non-error tool
result and the expected single in-memory session entry; the post-revocation
call returned 401 with an empty envelope; the session count was unchanged; the
unrelated credential retained its authenticated-but-forbidden result.

## Scope limits

This is a unit/protocol boundary result at the tested source. It does not
begin or consume the separately approved Codex lab session, does not use a
model provider, and is not semantic acceptance, customer approval, CI
enforcement, or production readiness. The three approved integrated outcomes
(cited supported answer; abstention without evidence; denial after revocation)
remain `NOT_RUN`, and a tested Responses function-call path from the controlled
provider is still missing.

Cleanup: the `httptest` servers and in-memory registry are closed by
`t.Cleanup`; no key material, raw transcript, or fixture file was persisted.
