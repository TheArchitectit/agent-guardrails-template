# Business readiness gap analysis

**Review date:** 2026-12-05
**Source:** `a445b55715f5ca5d90ea8b3100bf832c048fe000` (`origin/main`)
**Scope:** Agent Guardrails Template producer repository, its server and
consumer-facing integrations. This does not assess the separate AIGGP/DevGate
or OpenAgentPlatform repositories as products.

## Decision

**The repository does not establish general enterprise production readiness.**
It can support an engineering evaluation with synthetic data and a bounded,
owner-approved staging or read-only pilot. A production claim must wait for a
selected deployment profile, the remaining security and runtime evidence, an
operational rehearsal, and decisions by the actual business, security, data,
platform, release, and service owners.

The repository describes an active engineering project, not a finished
security product. Its agent instructions are advisory unless an identified
host hook or CI gate enforces them. MCP evidence does not itself authorize an
OpenAgentPlatform effect. Runtime capabilities have different integration
depths; a helper or library is not evidence that the production request path
calls it. See the [current platform baseline](../platform-current-state.md)
and the [product scope](../../README.md#current-status).

## Current evidence snapshot

At the pinned source baseline the generated OpenSpec index lists **68
canonical specifications**: 24 CLOSED, 2 PARTIAL, 15 OPEN, and 27 UNKNOWN,
and 24 active proposals with 40 archived changes. The December 4 archive
ceremony moved three packages from active proposals to the archive; this
assessment adds one new business-readiness proposal, so its candidate index
lists 25 active proposals. These are specification lifecycle states, not a
security certification or customer deployment score. In particular,
open specs cover production deployment, Kubernetes profile acceptance,
rollout ownership, recovery, multi-instance revocation, organization-scoped
document access, policy activation, multi-agent enforcement, and compliance
probe evidence. The [OpenSpec index](../../openspec/INDEX.md) is authoritative.

At the current source SHA, GitHub Actions recorded eight successful push
workflows and one failed Release Coverage workflow:

| Workflow | Run | Result |
| --- | --- | --- |
| Trusted Main Validation | [47535817358](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817358) | success |
| Team Validation | [47535817217](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817217) | success |
| Guardrails per-build acceptance | [47535817176](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817176) | success |
| Regression Guard | [47535817216](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817216) | success |
| Secret Validation | [47535817098](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817098) | success |
| Documentation Standards Check | [47535817136](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817136) | success |
| Guardrails Compliance Check | [47535817154](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817154) | success |
| Go Source Advisory Gate | [47535817232](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817232) | success |
| Release Coverage | [47535817115](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/47535817115) | **failure** |

The failure is exact and actionable: `HEAD` is `a445b557`, while the
annotated `v3.8.19` release tag points to `afc1d481`; the release workflow
requires them to match. The tag and changelog remain the last published
release identity. This is not a failed test-suite result, but it means the
push workflow set is not wholly green at the reviewed SHA. The
[December 2 owner handoff](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-02-owner-push.md)
contains earlier `afc1d48` receipts; those do not replace the current `a445`
run results.

## Gaps to business use

| Area | First-party evidence | Required handoff before the claim expands |
| --- | --- | --- |
| Product boundary and enforcement | README says agent guardrails do not automatically intercept actions an AI host never submits; some host integrations are advisory or mixed maturity. The current baseline labels injection detection, sandboxing, multi-agent, provenance, and compliance paths as having varied or library-only integration. | Product owner selects exactly which host/client routes are in scope. Integration owner proves the real event path, with allow, deny, unavailable, and no-effect controls. Do not advertise general host enforcement. See [runtime evidence plan](../sprints/plans/active-runtime-evidence.md) and [platform compatibility plan](../sprints/plans/active-platform-compatibility.md). |
| Deployment and secrets | The repository calls root Compose a local-development starting point: placeholder DB/Redis defaults, HTTP listeners, and an explicit migration step. A deploy profile, production guide, and disposable-cluster execution remain open tasks. | Platform owner selects one supported profile; security approves identity and secret sources; release owner pins the image. Platform and QA validate render/preflight and reject unsafe combinations before apply. Then execute the documented procedure in isolated staging. See [DEP-01](../../openspec/changes/archive/2026-12-09-dep01-render-kubernetes-profile/tasks.md) and [DEP-02](../../openspec/changes/archive/2026-12-09-dep02-reconcile-production-guide/tasks.md). |
| Identity and data access | The README reports scope × role × resource checks on MCP and REST, but says credential lifecycle/rotation and some decision-audit rows lack end-to-end exercise. Organization-scoped documents remain OPEN. | Identity, data, and application owners select a tenant boundary and test identity; verify allow/deny, cross-organization denial, revocation, redaction, and durable audit on the selected path. Keep customer records out of shared qualification fixtures. See [organization-scoped document tasks](../../openspec/changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/tasks.md) and [multi-instance revocation tasks](../../openspec/changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/tasks.md). |
| Runtime policy evidence | Policy packs exist, but activation is still tracked by an OPEN requirement. Multi-agent enforcement and live compliance probe evidence also remain OPEN. | Runtime owner demonstrates that the selected policy pack is loaded on the real request path, and supplies fail-closed/unavailable controls. Compliance owner maps only observed controls to a chosen framework and retains source evidence. No compliance attestation is established by a static mapping. See [TPL-45](../../openspec/changes/archive/2026-12-09-tpl45-policy-pack-activation-evidence/tasks.md), [TPL-46](../../openspec/changes/archive/2026-12-09-tpl46-multi-agent-enforcement-evidence/tasks.md), and [TPL-47](../../openspec/changes/archive/2026-12-09-tpl47-compliance-live-probe-evidence/tasks.md). |
| CI and MCP image qualification | The CI/environment change records owner receipts for a real image and Codex client, plus three-environment deterministic protocol evidence. Consumer fork-event behavior is NOT_RUN-unattainable in the single-owner project; the change's final archive task remains open. | Keep the fork event limitation explicit; reconcile the owner ruling with task 3.2b and the closure text before archive. For any adopting consumer, its administrators still own protected-check and runner acceptance. The separate [CI qualification witness handoff](https://github.com/TheArchitectit/guardrails-ci-qualification) is a dependency; this assessment is the producer-side view. |
| Operations and recovery | Production deployment procedure, rollout inventory, external-consumer verification, multi-instance revocation, and operational recovery are OPEN. No selected customer profile, agreed RTO/RPO, or production rehearsal is evidenced. | Product/service owner names accountable operators and support expectations. SRE, DBA, platform, and QA execute the isolated staging restore/rollback and readiness/drain rehearsal against owner-set objectives; publish redacted revision-bound evidence. See [active deployment and operations plan](../sprints/plans/active-deployment-operations.md). |
| Governance and release control | Enterprise charter, governance playbook, release calendar, tech stack, and ownership registry are plans/templates. The registry still marks most sample owners TBD. The calendar proposes a 12-month major-release program while the current product is `v3.8.19`; no signed board decision or current owner/cadence evidence appears in these docs. | Governance owner confirms whether the named boards/ceremonies exist, assigns real accountable roles, and approves a current release calendar and source-of-truth ownership registry. Release owner resolves the current tag mismatch. Do not present desired AWS/IaC/observability/compliance tools as deployed. |
| Support, privacy, procurement | The repository has a license and vulnerability-reporting policy, but the reviewed enterprise docs do not establish a support SLA, incident response window, customer DPA, retention/residency terms, procurement approval, or external assurance report. | Business, legal, privacy, security, and service owners decide the customer-specific terms and publish approved references. These cannot be signed by framework CI or inferred from an open-source license. |
| Catalog maturity | 27 specs are UNKNOWN and 15 OPEN; 2 are PARTIAL. The active plans contain host, runtime, deployment, or owner-dependent gaps. | Capability owners close requirements only with their required evidence and independent review. Keep the maturity statement tied to current generated catalog status; do not convert active or archived package counts into closure claims. |

## Bounded internal S0 disposition — 2026-12-05

The owner approved a bounded internal profile: Agent Guardrails MCP consumer, Codex client, synthetic runbook data, read-only retrieval through the controlled Gateway provider, $0 external spend, stop at any time, and cleanup of disposable copies on failure. The selected evidence environment and synthetic identity boundary, 30-minute session cap, no-on-call condition, and three required outcomes are recorded in the [top-level handoff](../../HANDOFF-agent-guardrails-template.md) and [producer-side local lab evidence](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-05-local-lab.md). This is internal engineering authorization. The Codex provider route and required outcomes remain NOT_RUN. It does not select a customer or production deployment, and does not close identity, service, recovery, or external owner decisions.

## Qualification sequence and handoffs

These phases have no calendar promises. They wait on the scope and owners
listed in S0; absent evidence stays `NOT_RUN`.

| Sprint | Dependency and accountable writer | Exit tests and evidence | Independent handoff |
| --- | --- | --- | --- |
| S0 — Select the business profile | Business/product owner with security, data, platform, and service owners | Named use case, environment, data classes, trusted identities, supported client routes, required controls, deployment profile, recovery/support objectives, and decision owners. | Lead verifies scope; the evidence collector opens a row for every missing owner decision. |
| S1 — Verify security behavior | Depends on S0. Runtime/security owner; use the existing security-conformance and runtime-evidence plans. | Run named positive, deny, unavailable, stale, isolation, redaction, and no-effect controls on the chosen path; bind results to source/config/policy versions. A fixture pass alone cannot prove a live client path. | Separate AppSec and QA reviewers inspect assertions, actual handlers, and redacted receipts. |
| S2 — Qualify deployment and operations | Depends on S0 and S1. Platform, SRE, DBA, and release owners; use DEP-01/02 and OPS-01/04. | Render and preflight one profile; prove unsafe config refuses before apply; execute migration/readiness and restore/rollback in isolated staging; compare measured outcomes with approved recovery objectives. | Separate platform/security/QA reviewer replays the written procedure from a clean staging state. |
| S3 — Qualify consumer/CI surfaces | Depends on S1 and the selected consumer. CI, integration, and client owners; use the active compatibility plan and CI environment proposal. | Run each supported client/runtime contract; verify required checks and protected path on the adopter's own repo; retain exact image/source digests. Label unattainable/synthetic cases explicitly. | Independent witness compares producer receipts with native CI/client runs; consumer admin accepts local protections. |
| S4 — Business acceptance | Depends on accepted S1–S3. Business, legal, privacy, security, procurement, and service owners. | Sign scope-specific operating, data, support, release, and risk decisions; link current evidence and record limitations and expiry/review dates. | Independent auditor gives a claim-by-claim verdict; lead reconciles; accountable owners retain business approval authority. |

## Claim boundary

An engineering readiness assessment may state a capability only for the exact
source/configuration, client surface, environment, and evidence class tested.
An unresolved required claim, an unqualified integration, an open owner
decision, stale evidence, or the current release-tag mismatch prevents a broad
production-readiness statement. This report is a producer-side gap analysis;
it is not a customer acceptance record or an audit opinion.

## Source routing

- [Current source-verified platform baseline](../platform-current-state.md)
- [Generated OpenSpec catalog and active changes](../../openspec/INDEX.md)
- [Active deployment and operations plan](../sprints/plans/active-deployment-operations.md)
- [Active runtime evidence plan](../sprints/plans/active-runtime-evidence.md)
- [Active platform compatibility plan](../sprints/plans/active-platform-compatibility.md)
- [CI environment and MCP-client qualification](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/proposal.md)
- [Enterprise aspirations and governance templates](INDEX.md)
