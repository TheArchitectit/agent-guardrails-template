# TPL-47 — compliance live-probe evidence (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 · **Image:**
`guardrail-mcp:tpl53-drill` (distroless nonroot) from source `f40de94`.

## 1.1 — the runtime, the framework, the probe sources

| Item | Value |
|---|---|
| Runtime | the authorized isolated runtime (lab-host-4 drill host — local profile + the isolated-local-bridge attestation; the distroless nonroot server over the drill postgres/redis) |
| Framework | `eu_ai_act` (the activated framework — the default compliance config: Enabled, ActiveFrameworks eu_ai_act + nist_rmf, ReportFormat json, EvidenceSources audit_logs/guardrail_events/metrics) |
| Probe sources | the server-owned probes (audit_trail, tool_call_logging, behavior_logging, provenance_tracking — each reading a live field) + the MultiAgentProbes (the chain bindings) + the engine probes |
| Collection interval | per invocation — the probes read live fields at report time (point-in-time measurement; the methodology names it) |
| Responsible owner | the lead (the drill run; the owner role is the drill's accountable) |
| Redaction requirement | the report carries status rows + observations only (no secrets, no credentials) |

## 1.2 — the three probe classes through the real MCP path

**Positive observed-control probes** (`guardrail_check_compliance`,
framework eu_ai_act):

| Requirement | Measured | Observed features (live detail) |
|---|---|---|
| art_9 Risk Management | partial | halt_conditions **active** + four_laws **active** — "bound in chains: code_generation, research_output, review_only" |
| art_12 Logging | active | audit_trail **active** ("audit events persist to a configured store") + tool_call_logging **active** |
| art_13 Transparency | active | behavior_logging **active** + provenance_tracking **active** |

**Absent/unavailable control probe**:

| Requirement | Measured | Observation |
|---|---|---|
| art_10 Data Governance | partial | content_filter_privacy **partial** — "content filter present with no semantic backend; classification fails closed rather than evaluating content" (the unavailable-backend fail-closed behavior, observed live) |

**Empty-probe refusal**:

| Requirement | Measured | Observation |
|---|---|---|
| art_11 Technical Documentation | unknown | technical_documentation **unknown** — "no probe registered for this feature"; gaps: ["unmeasured controls: technical_documentation"] — the unmeasured control is listed, never counted |
| art_99 (bogus) | — | `unknown requirement "art_99" in framework "eu_ai_act"` — the refusal |

`guardrail_collect_evidence` (art_9): completeness 0.8333, compliant false —
the evidence list with the same live observations.

## 1.3 — the measured report export + the comparison

`guardrail_generate_compliance_report` (framework eu_ai_act) →
**`evidence/tpl47-measured-report-eu-ai-act.json`** (the retained artifact):

- **overall_score: 37.5** · **methodology: `measured-runtime-probes-v1`** ·
  8 requirement rows · **unmeasured_requirements: ["art_11", "art_50"]**
  (listed separately — the score counts only measured requirements).
- **The comparison**: every covered row matches the check_compliance
  observation — art_9 partial/partial, art_10 partial (fail-closed content
  filter), art_11 unknown (no probe), art_12 active (audit_trail), art_13
  active (behavior logging/provenance). The runtime identity/config: the
  local-profile drill server with the built-in chains + the audit store —
  the observations' details ("bound in chains: …", "audit events persist to
  a configured store") are the runtime's actual state.
- **Declared vs measured**: the report carries both (the gaps rows pair
  declared_status with measured_status) — the declared/simulated boundary is
  visible per row.

## 1.4 — the report privacy + integrity

- **Privacy**: the report carries requirement rows, statuses, observations,
  gaps, recommendations — no secrets, no credentials, no tenant data.
- **Integrity metadata**: the methodology version (`measured-runtime-probes-v1`)
  + `generated_at` (2026-12-09T18:06:04Z) — recorded honestly: this report
  path carries the versioned methodology + timestamp as its integrity
  metadata (no signature/digest field on this path — an observation, not a
  claim).
- **Unknown/unmeasured rows**: art_11 + art_50 listed separately (never
  counted as passes).
- The retained artifact: the redacted report JSON (the file above) + this
  reviewer reference.

## 2.1 — no declaration-only rows

Every row's status derives from a **live probe** (methodology
measured-runtime-probes-v1): the observed features carry the runtime's live
detail (chain bindings, audit-store persistence); the unmeasured rows are
listed as unmeasured (never sourced from a declaration); the declared_status
appears only paired with the measured_status (the boundary is visible). No
row is sourced only from a declaration, a simulated query, or a
helper-only test.

## 2.2 — the unobservable controls + the gap map

| Unobservable | Status |
|---|---|
| art_11 technical_documentation | no probe registered — unmeasured (open gap) |
| art_50 (the second unmeasured) | unmeasured (open gap) |
| content_filter semantic classification | no backend configured — fail-closed partial (open gap until a backend is configured) |

Mapped to open gaps; **no compliance certification claim** — the report is a
measured-runtime observation set, not a certification (the workflow
follow-up).

## The teardown

tpl47-drill + tpl53-pg + tpl53-redis removed; tpl53-drill-net removed; zero
drill containers remain. The report artifact is retained in the package.