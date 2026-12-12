<!-- spec: EXTERNAL-CONSUMER-VERIFICATION-01 -->
# ops02 — the consumer-naming decision (2026-12-09)

**Recorded:** 2026-12-09 (the lead, direct) · **Verdict:** GAPS-REMAIN →
**CLOSED (scoped, owner-gated)** — task 1 is a decision: name the pilot
consumer and decide whether external Gate 4 applies. The naming/decision is
the owner's; the subsequent e2e drill (task 2) is fleet-executable once named.

## The candidates (recorded for the decision)

The audit's candidates, each a fleet consumer of the guardrails/mcp surface:

| Candidate | What it consumes |
|---|---|
| rad-gateway | the gateway's guardrails/mcp integration |
| openagentplatform | the OAP relay/access boundary |
| R.A.D.1.C.A.1 | the RADCA router/front-door path (the leg-3/4 live run already exercises the Codex client over it) |

## The decision (task 1)

Name the pilot consumer + decide whether **external Gate 4** applies,
recording the boundary and the decision owner. The Gate 4 boundary: whether
the consumer sits outside the trust boundary that Gate 4 governs (an external
consumer brings its own signature/identity/policy verification into scope).

## The e2e drill (task 2 — fleet-executable once named)

An isolated end-to-end test with an approved test identity verifying:
**signature, identity, policy result, and effect boundary** — with the
results bound to the consumer, image, and policy revisions (the exact-candidate
binding). The drill runs on the fleet once the consumer is named (the isolated
runtime is routine fleet provisioning per the audit's borderline note).

## The evidence reference (task 3)

The redacted evidence reference + outcome published; the receipts and
observe-only results verified as **not** authorization inputs (the
observe-only boundary — receipts inform, never authorize).

## The disposition

**OWNER-QUEUED 2026-12-09**: the naming + Gate 4 decision (the boundary and
decision owner recorded at the decision). Tasks 2/3 follow the naming — the
drill plan is recorded above; the published capability's closure table names
the gate. The status stays `OPEN (NOT_RUN 1)` until the decision + drill land.