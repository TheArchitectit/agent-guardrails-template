# Internal lab replay — 2026-12-05

## Approved profile

On 2026-12-05, the internal lab scope owner approved one operator using Codex
to answer a synthetic runbook question with read-only retrieval and a
controlled Gateway provider, with zero external spend and stop-at-any-time
scope. This authorizes only that internal exercise. It does not approve a
customer, production, external effect, support commitment, or service-level
promise. The source and fixtures contain no customer or personal data.

## Source-bound engineering replay

| Field | Result |
| --- | --- |
| Repository source | `5f17ecc445fc96e0113c34b98e107e2e8aecfb56` |
| Source tree | `3a276510d578a1e305c934ef0fa97b5cd992fb4e` |
| Harness | `bash scripts/run_mcp_image_codex_harness.sh --receipt <external-temp-path>` |
| Runtime | Rootless Podman disposable image; generated credentials; temporary PostgreSQL/Redis; internal network; loopback-published MCP endpoint |
| Migrations | 19 applied; six required tables verified |
| MCP initialize | PASS; negotiated `2025-03-26` |
| `tools/list` | PASS; the expected read-only `guardrail_advisor_list` is present |
| `guardrail_advisor_list` | PASS; returned the expected count of 9 |
| Image manifest | `sha256:099653829359e91e511726498ccc4fa824d8bc5d722d79db54199a3c975971ba` |
| Codex invocation | `NOT_RUN`; harness wrote `codex=not-run` and invoked no model |
| Cleanup | PASS; script removed its uniquely named containers, network, image, temporary credentials, and temporary directory on exit |

The harness is a real image and MCP protocol check. It is not a Codex host
session or source retrieval result. It proves none of the approved profile's
required answer citation, unsupported-evidence abstention, or post-revocation
denial cases. The no-model MCP call is retained as engineering evidence only.

## Remaining work and owner inputs

- **Codex client / controlled provider:** `scripts/codex_mcp_runtime_smoke.sh`
  uses a real Codex CLI, but requires model authorization. The harness offers
  `--run-codex`, which invokes that script. A temporary custom Codex profile can
  target a loopback Responses endpoint, but no reachable controlled Gateway
  upstream with verified function-call behavior is available in this worktree.
  The tested Gateway request fixture used Chat Completions and does not prove
  the Codex tool-call path. Therefore the Codex request was not sent. Identify
  or provision the controlled upstream and prove the Responses path before
  starting the approved one-session, at-most-30-minute live replay window.
- **Synthetic source retrieval:** prepare a non-sensitive source with stable
  citations, one answerable question, and one question with no supporting
  material. Record correct cited response and abstention separately.
- **Revocation:** use only an isolated synthetic identity and fake/read-only
  effect boundary. Revoke it in the throwaway fixture and verify denial; do
  not exercise a live or customer credential.
- **Actual host/CI enforcement:** no Codex hook or Codex registration is
  shipped in this repository. The Copilot VS Code MCP config and OpenCode
  carriers are separate surfaces. No protected consumer workflow, branch
  rule, trusted key, or release configuration was changed or approved here.
- **Service/customer acceptance:** still open; the internal operator role
  cannot accept customer data terms, uptime, support, or production use.



## Codex custom-provider configuration check

The installed Codex CLI is `0.171.0-alpha.13.2`. Its isolated temporary
`CODEX_HOME` profile selected a custom provider with loopback `base_url`,
`wire_api="responses"`, and no default-account credentials. Local bundled
model-catalog and MCP-list commands returned successfully; no inference request
was sent and no endpoint was called. The temporary profile pointed at an unused
loopback URL and was removed after the check. Codex's subcommands do not accept
`--strict-config`, so this is limited to local profile-load behavior. The
normal user Codex configuration has no custom provider, and local Ollama is not
running. The current [Codex configuration contract](https://developers.openai.com/ja-JP/docs/config-file/config-reference) documents custom provider
`base_url` and `wire_api=responses`; it does not establish compatibility with
this Gateway candidate.

Gateway code registers `/v1/responses` and includes Responses input/function
parsing and an SSE message-text encoder, but the execution receipt above used
`/v1/chat/completions`. The existing Responses tests exercise basic payloads and
text streams, not Codex's function-call return path. The current
`ResponsesStreamEncoder.Encode` emits text deltas and has no outbound function
call event mapping. Until a controlled, zero-cost upstream returns the needed
Responses function call and a read-only MCP invocation is independently
replayed, the Codex retrieval trial and its three outcomes stay `NOT_RUN`.


## Go module suite and root local-CI gate

Using the exact declared Go toolchain from a disposable official image, I ran
`CGO_ENABLED=1 go test ./...` from `mcp-server/` at source
`5f17ecc445fc96e0113c34b98e107e2e8aecfb56`. The first minimal-image attempt
lacked shell/runtime prerequisites and was not credited. The final rerun added
`build-base`, `util-linux`/`prlimit`, Python 3 (with the expected `python`
command), and `curl`; the full Go package suite completed with **exit 0**. The
long `internal/mutationkill` package passed (118.859 seconds), as did
`internal/guardrails`, `internal/mcp`, and the other packages. The container was
disposable and not a deployment target.

The repository wrapper `bash scripts/run_local_ci.sh` remains **NOT_RUN past its
prerequisite gate** on the host: it found Go `1.23.4` and `govulncheck 1.8.0`,
while the wrapper requires module toolchain Go `1.26.11` and `govulncheck
1.10.0`. No hosted workflow was dispatched for this unpushed worktree. The
changed readiness package itself passes strict validation; whole-tree strict
validation has 24/93 pre-existing proposal failures caused by warnings about
delta text above the first `##` section. Documentation links (1908/941) and
`regression_check.py --all` passed at the edited worktree.
