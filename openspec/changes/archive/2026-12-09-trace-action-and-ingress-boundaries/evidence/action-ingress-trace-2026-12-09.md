# RUN-03 — action and ingress boundary trace (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 (the ingress
drill) + the tpl44 fixture battery (the action cases).

## 1. The destructive-action inventory (task 1)

Each claimed destructive action surface → the guardrail call site that runs
**before** the effect (or the narrowed claim):

| Surface | Guardrail call site before the effect | Evidence |
|---|---|---|
| Pi file edit/write | `createPreEditHandler` (tool_call event) — the read-before-edit Four Laws rule + the scope check | tpl44 E1 (never-read edit → blocked, effect 0) / E2 (read-tracked → allowed, effect 1) |
| Pi bash | `createBashPermissionHandler` — the halt checker + allow-danger/typeback + the scope prompt + the allow-list | tpl44 B1 (read-only → allowed) / B2 (catastrophic + failed typeback → blocked, effect 0) / B3b (destructive → scope prompt → allowed) |
| Pi non-bash tools | `createPermissionHandler` — the permission policy (auto/ask/blocked) | tpl44 B3 (ask → denied with the confirmation reason) / B4 (blocked → denied, effect 0) |
| Server mutating built-ins (write_file/edit_file/git_commit — R27.6) | the registration opt-in (the mutating set registers only on the explicit per-process opt-in) + the audit trail | the narrowed claim: the server-side pre-EFFECT gating is the consumer's handler (the Pi surfaces above); the server contributes the audit + the scan, not a pre-effect gate — **the claim is narrowed accordingly** |
| Explicit MCP analysis tools | caller-invoked (the client calls the scan/provenance tools — no consumer integration implies automatic gating) | the ingress inventory below + the scoping note |

## 2. The action cases (task 2)

The tpl44 fixture battery (the synthetic host lifecycle — the production
registration + dispatch with effect counters):

- **Benign permitted**: E2 (read-tracked edit → allowed, effect 1), B1
  (read-only bash → allowed, effect 1), B3b (scope-prompt allow → effect 1).
- **Denied**: E1 (never-read edit → blocked), B2 (catastrophic + failed
  typeback → blocked), B3/B4 (ask/blocked → denied).
- **Denial prevents the effect**: every denied case's effect counter stays
  **zero** (the host executes an effect only when the dispatch does not
  block).
- **The documented disclosure**: the denial carries the block reason (the
  result) + the violation-log entry (read-before-edit / halt-when-uncertain /
  the permission policy) — the disclosure path exercised per case.

## 3. The external-content ingress inventory (task 3)

| Surface | Provenance assignment before acceptance | Evidence |
|---|---|---|
| `guardrail_scan_external_content` | the `source_type` channel (file/api/tool_output/…) → the recorded provenance verdict (id + source + trust_level + timestamp + **content hash**) + the sanitized text | the drill: file channel → `prov_f443dd3af7069a81` (source file, hash sha256:f443dd3a…); api channel → `prov_bf5900d1e76fa3c7` (source api) |
| `guardrail_mark_provenance` | the marker wrap — `[UNTRUSTED SOURCE: <channel> | id=<prov>]\n<content>\n[END UNKNOWN CONTENT]` (known: true against the recorded scan) | the drill: the marked content carries the channel + id |
| `guardrail_check_provenance` | the recorded-verdict lookup by content_id — found (source/trust/timestamp/hash + the scan result) or not-found | the drill: recorded → found:true; unknown → found:false, "no recorded scan for this id (unknown, or the record expired)" |
| The injection-defense handler (tool_call) | the consumer-side handler on the tool_call event (the Pi surface) | the tpl44 registration (createInjectionDefenseHandler) |
| Uninstrumented paths | **classified unverifiable** — content that enters without a scan carries no provenance marker; the check reports not-found (the missing-instrumentation handling) | the drill: the unknown-id check |

## 4. The ingress cases (task 4)

Through the real MCP dispatch (the lab-host-4 drill server, local profile):

1. **Channel-derived provenance**: the scan with `source_type: file` →
   `source: "file"` + the provenance id; `source_type: api` → `source: "api"`
   — the channel is recorded per scan (the two channels above).
2. **Sanitization + detection**: the zero-width-hidden text → the sanitized
   output ("Hidden text" — the invisible characters stripped) + the injection
   detection (safe:false, action scan_and_warn on the injection fixture; the
   api fixture scanned safe:true — the fixture-level behavior recorded).
3. **Missing-instrumentation handling**: the unknown content_id →
   found:false with the recorded reason (unknown or expired).
4. **The explicit MCP scan tools scoped to caller-invoked analysis**: the
   scan/mark/check tools are called by the client (the caller); no consumer
   integration implies automatic invocation — the provenance marker is
   advisory to the consumer (the scoped claim, task 4's boundary).

## The scoping (task 4's boundary)

The explicit MCP scan tools are scoped to **caller-invoked analysis**: the
repository's claim is the scan/mark/check capability + the provenance
records, not an automatic consumer-side gate (the consumer integration would
be a separate claim — none is present, so the scoped claim stands).

## The teardown

tr03-drill + tpl53-pg + tpl53-redis removed; tpl53-drill-net removed; zero
drill containers remain.