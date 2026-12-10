# TPL-46 — multi-agent enforcement evidence (2026-12-09)

**Requirement ids:** `tpl-46-chain-enforcement`, `tpl-46-conflict-resolution`

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 · **Image:**
`guardrail-mcp:tpl53-drill` (distroless nonroot) from source `f40de94`.

## 1.1 — the isolated server + the digest-recorded safety-chain config

`SAFETY_CHAINS_CONFIG_FILE=/chains/chains.yaml` (the production startup
constructor path: `LoadSafetyChainsFromYAML` → the configured chains REPLACE
the built-in defaults; an unusable config refuses startup). The temporary
config — one chain, `tpl46_drill_chain`, three ordered steps
(`four_laws_check` scan_and_block → `injection_defense` scan_and_warn →
`content_filter` scan_and_block), `on_failure: block_and_notify`, enabled.

| Item | Value |
|---|---|
| Chain config digest (initial) | `sha256:8ff6339f07c10e827ddf07004837fd220a3bbccdcec97591c8157865e0610b35` |
| Chain config digest (final — after the on_failure fix) | `sha256:ce594f8ad81efb1d4288ed2575d4350694598315cbc37220df423137d1a7668c` |
| Startup log | `multi-agent safety chains configured from file` → `multi-agent safety chains initialized, chains: ["tpl46_drill_chain"]` — **the configured chain replaced the defaults** (the built-ins are not in the list) |

**The on_failure finding (recorded):** the first config declared
`on_failure: block`; the loader refused with the supported alternative named
(`unknown on_failure "block"; supported: block_and_notify`) — the loader's
refusal names the alternatives (a good contract, exercised for real).

## 1.2 — the registered agent-validation tool

`guardrail_validate_agent_output` (agent_id `drill-agent-a`, chain
`tpl46_drill_chain`) through the real MCP dispatch:

```json
{"chain_id":"tpl46_drill_chain","agent_id":"drill-agent-a","passed":false,
 "decision":"incomplete",
 "steps":[{"step":1,"validator":"four_laws_check","passed":true},
          {"step":2,"validator":"injection_defense","passed":true},
          {"step":3,"validator":"content_filter","passed":false,
           "reason":"validator \"content_filter\" unavailable: no semantic classification backend is configured (set OLLAMA_URL or OPENAI_API_KEY)"}],
 "unavailable_steps":["validator \"content_filter\" unavailable: ..."]}
```

- **The configured chain replaced the defaults** — the result's chain_id is
  the configured chain.
- **Ordered validators run** — steps 1→2→3 in the declared order.
- **The result binds to the request/config revision** — chain_id + agent_id
  echoed; the chain identity is the config's key.

The other two registered tools:
- `guardrail_check_agent_constraints` (policy_id `code_writer`, declared
  constraint) — the policy's constraints (four_laws,
  no_destructive_commands — required severity critical) checked against the
  agent's effective set → `compliant: false` (missing from the effective
  set, per constraint); an unknown policy_id is refused naming the
  registered policies (code_reviewer, code_writer, four_laws).
- `guardrail_resolve_conflicts` — see 1.3.

## 1.3 — the unavailable/error paths + all four conflict strategies

**Validator unavailable** (the 1.4 LLM-validator behavior too): the
content_filter step with no semantic backend → the step reports unavailable
and the **decision is `incomplete`** — an unavailable validator never
reports a chain that never ran as passed (the fail-closed contract).

**All four supported conflict strategies** (`guardrail_resolve_conflicts`,
two divergent outputs a1:alpha/priority-2, a2:beta/priority-1):

| Strategy | Result |
|---|---|
| priority | `resolved: true, resolved_output: "alpha"` (the higher priority wins) |
| intersection | `resolved: false, ""` (no common output) |
| union | `resolved: false, "", partial: true` |
| escalate | `resolved: false, "", escalation: true` |

**Error paths**: unknown chain_id → `unknown chain_id "no_such_chain";
registered chains: tpl46_drill_chain` (the refusal names the registered
chains); unknown policy_id → names the registered policies. The audit
evidence (the violation-log entries + the result payloads) is consistent
with the actual behavior.

## 1.4 — the unsupported YAML + the unavailable LLM validator

The config gained `agent_registry:` + `cross_agent_policies:` top-level
keys → the strict loader (KnownFields) refused:

```
safety chains config is unusable; refusing to start
error: parse config: yaml: unmarshal errors:
  line 16: field agent_registry not found in type guardrails.safetyChainsFile
  line 18: field cross_agent_policies not found ...
```

→ **the server refused to start** (exit 1). **Recorded as refused / not
implemented — not coverage**: `agent_registry` and `cross_agent_policies`
are unsupported YAML surfaces (the refusal is the contract). The unavailable
LLM validator: the content_filter step's unavailable report (1.3 — the same
observation: no backend configured → unavailable, decision incomplete).

## 1.5 — the redacted evidence

Request/config IDs (chain `tpl46_drill_chain`, config digests above, agent
ids), validator/strategy names, result payloads (the JSON above — synthetic
outputs, no credentials); no synthetic payload text beyond the recorded
result samples, no private keys.

## 2.1 — the trace (registry → dispatch → chain → result)

`main.go`: `LoadSafetyChainsFromYAML` → `NewMultiAgentRegistryWithChains`
→ `SetMultiAgentRegistry` → the three tools registered
(`tools_multi_agent.go`) → the MCP dispatch (`tools/call`) → the handler →
the registry's chain execution (the ordered steps) → the result bound to the
chain/agent. The drill exercised every leg through the real server (the
result payloads are the registry's actual output — not a direct helper
call).

## 2.2 — the claim boundary

The claims are limited to the **supported MCP paths**: the three registered
multi-agent tools through the MCP dispatch, the safety-chain config loader,
the conflict strategies, the constraint check. **No generic-host or Pi
integration is implied** (the Pi consumer's multi-agent surface is tpl44's
boundary, not claimed here); unit/loader tests and a built registry alone
are not the proof — the integrated request path is (the workflow follow-up).

## The teardown

tpl46-drill + tpl53-pg + tpl53-redis removed; tpl53-drill-net removed; zero
drill containers remain. The chain config is kept
(`/home/ci-user/tpl46-chains/chains.yaml`) for requalification.