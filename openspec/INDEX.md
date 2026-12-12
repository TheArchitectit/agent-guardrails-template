# OpenSpec index

> **Maintained inventory.** This file has no checked-in generator. To update it,
> enumerate every `openspec/specs/**/spec.md` by repository-relative path, sort
> by full path, and derive status from that file's own closure table or explicit
> `Status:` line. Also enumerate active and archived change proposals and audit
> records below. Run the pinned strict spec validator after editing. Never merge
> rows by short slug or infer status from archive task checkboxes.

[Canonical specs](#canonical-specifications) · [Active changes](#active-changes) · [Archived changes](#archived-changes) · [Audit records](#audit-records) · [Sprint plans and agent assignments](../docs/sprints/plans/README.md)

## Canonical specifications

**69 specs** — CLOSED 5 | PARTIAL 0 | OPEN 38 | UNKNOWN 26

| Spec path | Title | Status | Evidence |
|---|---|---|---|
| [`agent-install-path-preservation/spec.md`](specs/agent-install-path-preservation/spec.md) | agent-install-path-preservation Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#agent-install-path-preservation) |
| [`assembly-runtime-evidence/spec.md`](specs/assembly-runtime-evidence/spec.md) | assembly-runtime-evidence Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`audit-proposal-text-integrity/spec.md`](specs/audit-proposal-text-integrity/spec.md) | audit-proposal-text-integrity Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#audit-proposal-text-integrity) |
| [`business-readiness-evidence/spec.md`](specs/business-readiness-evidence/spec.md) | business-readiness-evidence Specification | **CLOSED** | Closure table: EXERCISED 3 |
| [`categories-and-actions/spec.md`](specs/categories-and-actions/spec.md) | categories-and-actions Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`ci-environment-parity/spec.md`](specs/ci-environment-parity/spec.md) | CI Environment Parity Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); consumer fork event NOT_RUN — task 1.3b blocked  [Plan](../docs/sprints/plans/active-platform-compatibility.md#qualify-ci-environment-and-mcp-client) |
| [`classification-and-mediation/spec.md`](specs/classification-and-mediation/spec.md) | classification-and-mediation Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`commit-attribution-records/spec.md`](specs/commit-attribution-records/spec.md) | commit-attribution-records Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#commit-attribution-records) |
| [`compliance-probe-report-evidence/spec.md`](specs/compliance-probe-report-evidence/spec.md) | compliance-probe-report-evidence Specification | **CLOSED** | Status: CLOSED (EXERCISED 1) |
| [`conformance-and-evidence/spec.md`](specs/conformance-and-evidence/spec.md) | conformance-and-evidence Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`devgate-pin-ownership/spec.md`](specs/devgate-pin-ownership/spec.md) | devgate-pin-ownership Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`evidence-and-conformance/spec.md`](specs/evidence-and-conformance/spec.md) | evidence-and-conformance Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`external-consumer-verification/spec.md`](specs/external-consumer-verification/spec.md) | external-consumer-verification Specification | **OPEN** | Status: OPEN (NOT_RUN 1) |
| [`gitlab-python-job-dependencies/spec.md`](specs/gitlab-python-job-dependencies/spec.md) | gitlab-python-job-dependencies Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#gitlab-python-job-dependencies) |
| [`gitleaks-runner-installation/spec.md`](specs/gitleaks-runner-installation/spec.md) | gitleaks-runner-installation Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#gitleaks-runner-installation) |
| [`go-advisory-automation/spec.md`](specs/go-advisory-automation/spec.md) | go-advisory-automation Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`go-advisory-evidence/spec.md`](specs/go-advisory-evidence/spec.md) | go-advisory-evidence Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`ide-client-initialization/spec.md`](specs/ide-client-initialization/spec.md) | ide-client-initialization Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#ide-client-initialization) |
| [`ide-rest-endpoint/spec.md`](specs/ide-rest-endpoint/spec.md) | ide-rest-endpoint Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#ide-rest-endpoint) |
| [`ide-selection-contract/spec.md`](specs/ide-selection-contract/spec.md) | ide-selection-contract Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`ide03-jetbrains-runtime/spec.md`](specs/ide03-jetbrains-runtime/spec.md) | ide03-jetbrains-runtime Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); source-verified 2026-12-04, gradle re-run NOT_RUN  [Plan](../docs/sprints/plans/active-platform-compatibility.md#ide03-jetbrains-runtime-followup) |
| [`indirect-injection-provenance-records/spec.md`](specs/indirect-injection-provenance-records/spec.md) | indirect-injection-provenance-records Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`isolation-levels/spec.md`](specs/isolation-levels/spec.md) | isolation-levels Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`javascript-dependency-advisory-review/spec.md`](specs/javascript-dependency-advisory-review/spec.md) | javascript-dependency-advisory-review Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`jetbrains-plugin-compatibility/spec.md`](specs/jetbrains-plugin-compatibility/spec.md) | jetbrains-plugin-compatibility Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`kubernetes-profile-evidence/spec.md`](specs/kubernetes-profile-evidence/spec.md) | kubernetes-profile-evidence Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`legacy-ci-go-toolchain-selection/spec.md`](specs/legacy-ci-go-toolchain-selection/spec.md) | legacy-ci-go-toolchain-selection Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#legacy-ci-go-toolchain-selection) |
| [`local-docker-compose-pilot/spec.md`](specs/local-docker-compose-pilot/spec.md) | local-docker-compose-pilot Specification | **OPEN** | Status: OPEN (the Windows launcher acceptance is host-gated — scoped; the spec's acceptance status names the gate  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#local-docker-compose-pilot) |
| [`local-draft-ci-evidence/spec.md`](specs/local-draft-ci-evidence/spec.md) | local-draft-ci-evidence Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#local-draft-ci-evidence) |
| [`mcp-docker-context/spec.md`](specs/mcp-docker-context/spec.md) | mcp-docker-context Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#mcp-docker-context) |
| [`mcp-image-codex-client-acceptance/spec.md`](specs/mcp-image-codex-client-acceptance/spec.md) | mcp-image-codex-client-acceptance Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); receipt-based  [Plan](../docs/sprints/plans/active-platform-compatibility.md#qualify-ci-environment-and-mcp-client) |
| [`mcp-session-topology/spec.md`](specs/mcp-session-topology/spec.md) | mcp-session-topology Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); preflight scenario exercised, drills pending  [Plan](../docs/sprints/plans/active-deployment-operations.md#tpl53-qualify-mcp-session-topology) |
| [`multi-agent-runtime-enforcement/spec.md`](specs/multi-agent-runtime-enforcement/spec.md) | multi-agent-runtime-enforcement Specification | **CLOSED** | Status: CLOSED (EXERCISED 2) |
| [`multi-instance-revocation-evidence/spec.md`](specs/multi-instance-revocation-evidence/spec.md) | multi-instance-revocation-evidence Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`numbered-design-status-evidence/spec.md`](specs/numbered-design-status-evidence/spec.md) | numbered-design-status-evidence Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#numbered-design-status-evidence) |
| [`openspec-archive-provenance/spec.md`](specs/openspec-archive-provenance/spec.md) | openspec-archive-provenance Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#openspec-archive-provenance) |
| [`openspec-catalog-identity/spec.md`](specs/openspec-catalog-identity/spec.md) | openspec-catalog-identity Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#openspec-catalog-identity) |
| [`openspec-strict-validation/spec.md`](specs/openspec-strict-validation/spec.md) | openspec-strict-validation Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#openspec-strict-validation) |
| [`operational-recovery-rehearsal/spec.md`](specs/operational-recovery-rehearsal/spec.md) | operational-recovery-rehearsal Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`optional-mcp-surface-authorization/spec.md`](specs/optional-mcp-surface-authorization/spec.md) | optional-mcp-surface-authorization Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); regression PASS 2026-12-04  [Plan](../docs/sprints/plans/active-deployment-operations.md#tpl52-enforce-optional-surface-authorization) |
| [`organization-scoped-document-access/spec.md`](specs/organization-scoped-document-access/spec.md) | organization-scoped-document-access Specification | **OPEN** | Status: OPEN (NOT_RUN 1) |
| [`pi-consumer-runtime-evidence/spec.md`](specs/pi-consumer-runtime-evidence/spec.md) | pi-consumer-runtime-evidence Specification | **CLOSED** | Status: CLOSED (EXERCISED 2) |
| [`pi-mcp-sdk-development/spec.md`](specs/pi-mcp-sdk-development/spec.md) | pi-mcp-sdk-development Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#pi-mcp-sdk-development) |
| [`pi-package-identity/spec.md`](specs/pi-package-identity/spec.md) | pi-package-identity Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#pi-package-identity) |
| [`platform-skill-file-destinations/spec.md`](specs/platform-skill-file-destinations/spec.md) | platform-skill-file-destinations Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#platform-skill-file-destinations) |
| [`platform-state-evidence/spec.md`](specs/platform-state-evidence/spec.md) | platform-state-evidence Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#platform-state-evidence) |
| [`policy-and-conformance/spec.md`](specs/policy-and-conformance/spec.md) | policy-and-conformance Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`policy-pack-runtime-activation/spec.md`](specs/policy-pack-runtime-activation/spec.md) | policy-pack-runtime-activation Specification | **CLOSED** | Status: CLOSED (EXERCISED 1) |
| [`postgres-connection-credential-encoding/spec.md`](specs/postgres-connection-credential-encoding/spec.md) | postgres-connection-credential-encoding Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#postgres-connection-credential-encoding) |
| [`production-deployment-procedure/spec.md`](specs/production-deployment-procedure/spec.md) | production-deployment-procedure Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`prompt-injection-classification-and-mediation/spec.md`](specs/prompt-injection-classification-and-mediation/spec.md) | prompt-injection-classification-and-mediation Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`prompt-injection-evidence-and-conformance/spec.md`](specs/prompt-injection-evidence-and-conformance/spec.md) | prompt-injection-evidence-and-conformance Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`provenance-policy-and-conformance/spec.md`](specs/provenance-policy-and-conformance/spec.md) | provenance-policy-and-conformance Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`provenance-records/spec.md`](specs/provenance-records/spec.md) | provenance-records Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`python-test-suite-inventory/spec.md`](specs/python-test-suite-inventory/spec.md) | python-test-suite-inventory Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#python-test-suite-inventory) |
| [`python-utc-timestamps/spec.md`](specs/python-utc-timestamps/spec.md) | python-utc-timestamps Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#python-utc-timestamps) |
| [`regression-guard-committed-diff/spec.md`](specs/regression-guard-committed-diff/spec.md) | regression-guard-committed-diff Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#regression-guard-committed-diff) |
| [`regression-guard-step-output/spec.md`](specs/regression-guard-step-output/spec.md) | regression-guard-step-output Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#regression-guard-step-output) |
| [`release-metadata-delivery/spec.md`](specs/release-metadata-delivery/spec.md) | release-metadata-delivery Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); [v3.8.15 release evidence](changes/archive/2026-12-02-release-tpl35-publish-approved-main/evidence.md)  [Plan](../docs/sprints/plans/canonical-plan-platform-ci.md#release-metadata-delivery) |
| [`rollout-inventory-and-ownership/spec.md`](specs/rollout-inventory-and-ownership/spec.md) | rollout-inventory-and-ownership Specification | **OPEN** | Status: OPEN (NOT_RUN 1) |
| [`sandbox-conformance-and-evidence/spec.md`](specs/sandbox-conformance-and-evidence/spec.md) | sandbox-conformance-and-evidence Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`sandbox-isolation-levels/spec.md`](specs/sandbox-isolation-levels/spec.md) | sandbox-isolation-levels Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`semantic-filtering-categories-and-actions/spec.md`](specs/semantic-filtering-categories-and-actions/spec.md) | semantic-filtering-categories-and-actions Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`semantic-filtering-evidence-and-conformance/spec.md`](specs/semantic-filtering-evidence-and-conformance/spec.md) | semantic-filtering-evidence-and-conformance Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`team-cli-backend-distribution/spec.md`](specs/team-cli-backend-distribution/spec.md) | team-cli-backend-distribution Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl) |
| [`team-cli-output-contract/spec.md`](specs/team-cli-output-contract/spec.md) | team-cli-output-contract Specification | **OPEN** | Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl); regression PASS 2026-12-04  [Plan](../docs/sprints/plans/active-platform-compatibility.md#reconcile-team-cli-output-contract) |
| [`test-fixture-permissions/spec.md`](specs/test-fixture-permissions/spec.md) | test-fixture-permissions Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#test-fixture-permissions) |
| [`validation-regex-cache/spec.md`](specs/validation-regex-cache/spec.md) | validation-regex-cache Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-quality-evidence.md#validation-regex-cache) |
| [`vscode-extension-linting/spec.md`](specs/vscode-extension-linting/spec.md) | vscode-extension-linting Specification | **UNKNOWN** | No status or closure table  [Plan](../docs/sprints/plans/canonical-plan-runtime-integrations.md#vscode-extension-linting) |

## Reading the status

- **CLOSED** — the spec explicitly says CLOSED or every requirement row is
  `EXERCISED`.
- **PARTIAL** — at least one requirement is `EXERCISED` and at least one is
  `WIRED`, `ABSENT`, `NOT_RUN`, or `DIFFERS`.
- **OPEN** — a closure table exists, but no requirement reaches `EXERCISED`.
- **UNKNOWN** — no closure table and no explicit `Status:` line exists. This is
  a documentation gap, not a claim that the work is unfinished.

The audit snapshot at `943bcf6` contained 15 specs (the eight verbose paths and
seven short paths). This inventory contains 68 paths: archived changes added specifications, and the
2026-12-04 change-closure pass published 21 capability specs from active change
deltas (10 further deltas that modify already-published requirements were deferred
to archive ceremony — see each delta's status note). Every added path remains
independently listed.
See the [2026-11-25 template inventory evidence](changes/archive/2026-11-25-inv01-canonical-openspec-inventory/evidence.md)
for the count reconciliation and the historically distinct AIGGP specs.

## Active changes

**0 active proposals**

These directories contain proposals still outside the archive. Directory placement is not a completion claim; review each change’s tasks and evidence.

- [assess-business-readiness](changes/archive/2026-12-09-assess-business-readiness/proposal.md) · [design](changes/archive/2026-12-09-assess-business-readiness/design.md) · [business-readiness evidence delta](changes/archive/2026-12-09-assess-business-readiness/specs/business-readiness-evidence/spec.md) · [tasks and acceptance record](changes/archive/2026-12-09-assess-business-readiness/tasks.md) · [sprint plan](../docs/sprints/plans/business-readiness-qualification.md)
- [audit-javascript-dev-dependencies](changes/archive/2026-12-09-audit-javascript-dev-dependencies/proposal.md) · [tasks](changes/archive/2026-12-09-audit-javascript-dev-dependencies/tasks.md) · [sprint plan](../docs/sprints/plans/active-platform-compatibility.md#audit-javascript-dev-dependencies)
- [bind-assembly-to-runtime-evidence](changes/archive/2026-12-09-bind-assembly-to-runtime-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-bind-assembly-to-runtime-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#bind-assembly-to-runtime-evidence)
- [bind-decision-evidence-context](changes/archive/2026-12-09-bind-decision-evidence-context/proposal.md) · [tasks](changes/archive/2026-12-09-bind-decision-evidence-context/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#bind-decision-evidence-context)
- [dep01-render-kubernetes-profile](changes/archive/2026-12-09-dep01-render-kubernetes-profile/proposal.md) · [tasks](changes/archive/2026-12-09-dep01-render-kubernetes-profile/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#dep01-render-kubernetes-profile)
- [dep02-reconcile-production-guide](changes/archive/2026-12-09-dep02-reconcile-production-guide/proposal.md) · [tasks](changes/archive/2026-12-09-dep02-reconcile-production-guide/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#dep02-reconcile-production-guide)
- [implement-semantic-redaction-evidence](changes/archive/2026-12-09-implement-semantic-redaction-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-implement-semantic-redaction-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#implement-semantic-redaction-evidence)
- [ops01-approve-rollout-inventory](changes/archive/2026-12-09-ops01-approve-rollout-inventory/proposal.md) · [tasks](changes/archive/2026-12-09-ops01-approve-rollout-inventory/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#ops01-approve-rollout-inventory)
- [ops02-verify-external-consumer](changes/archive/2026-12-09-ops02-verify-external-consumer/proposal.md) · [tasks](changes/archive/2026-12-09-ops02-verify-external-consumer/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#ops02-verify-external-consumer)
- [ops03-verify-multi-instance-revocation](changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/proposal.md) · [tasks](changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#ops03-verify-multi-instance-revocation)
- [ops04-rehearse-operational-recovery](changes/archive/2026-12-09-ops04-rehearse-operational-recovery/proposal.md) · [tasks](changes/archive/2026-12-09-ops04-rehearse-operational-recovery/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#ops04-rehearse-operational-recovery)
- [qualify-ci-environment-and-mcp-client](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/proposal.md) · [tasks](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/tasks.md) · [worker receipts](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence.md) · [security-row parity](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/security-row-parity.md) · [runner and Docker context evidence](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/runner-and-context-evidence.md) · [MCP image and runner qualification](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-02-owner-push.md) · [offline fork guard matrix](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/fork-guard-matrix.md) · [task 1.4b parity evidence](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/task-1.4b-parity-evidence.md) · [sprint plan](../docs/sprints/plans/active-platform-compatibility.md#qualify-ci-environment-and-mcp-client)
- [qualify-jetbrains-plugin-compatibility](changes/archive/2026-12-09-qualify-jetbrains-plugin-compatibility/proposal.md) · [tasks](changes/archive/2026-12-09-qualify-jetbrains-plugin-compatibility/tasks.md)
- [reconcile-devgate-pin-ownership](changes/archive/2026-12-09-reconcile-devgate-pin-ownership/proposal.md) · [tasks](changes/archive/2026-12-09-reconcile-devgate-pin-ownership/tasks.md) · [sprint plan](../docs/sprints/plans/active-release-and-toolchain.md#reconcile-devgate-pin-ownership)
- [release-gate-conformance-reports](changes/archive/2026-12-09-release-gate-conformance-reports/proposal.md) · [tasks](changes/archive/2026-12-09-release-gate-conformance-reports/tasks.md) · [sprint plan](../docs/sprints/plans/active-release-and-toolchain.md#release-gate-conformance-reports)
- [tpl43-windows-cold-start-acceptance](changes/archive/2026-12-09-tpl43-windows-cold-start-acceptance/proposal.md) · [tasks](changes/archive/2026-12-09-tpl43-windows-cold-start-acceptance/tasks.md) · [sprint plan](../docs/sprints/plans/active-platform-compatibility.md#tpl43-windows-cold-start-acceptance)
- [tpl44-pi-consumer-runtime-evidence](changes/archive/2026-12-09-tpl44-pi-consumer-runtime-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-tpl44-pi-consumer-runtime-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-platform-compatibility.md#tpl44-pi-consumer-runtime-evidence)
- [tpl45-policy-pack-activation-evidence](changes/archive/2026-12-09-tpl45-policy-pack-activation-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-tpl45-policy-pack-activation-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#tpl45-policy-pack-activation-evidence)
- [tpl46-multi-agent-enforcement-evidence](changes/archive/2026-12-09-tpl46-multi-agent-enforcement-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-tpl46-multi-agent-enforcement-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#tpl46-multi-agent-enforcement-evidence)
- [tpl47-compliance-live-probe-evidence](changes/archive/2026-12-09-tpl47-compliance-live-probe-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-tpl47-compliance-live-probe-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#tpl47-compliance-live-probe-evidence)
- [tpl53-qualify-mcp-session-topology](changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/proposal.md) · [tasks](changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#tpl53-qualify-mcp-session-topology)
- [tpl54-qualify-organization-scoped-documents](changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/proposal.md) · [tasks](changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/tasks.md) · [sprint plan](../docs/sprints/plans/active-deployment-operations.md#tpl54-qualify-organization-scoped-documents)
- [trace-action-and-ingress-boundaries](changes/archive/2026-12-09-trace-action-and-ingress-boundaries/proposal.md) · [tasks](changes/archive/2026-12-09-trace-action-and-ingress-boundaries/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#trace-action-and-ingress-boundaries)
- [verify-sandbox-runtime-conformance](changes/archive/2026-12-09-verify-sandbox-runtime-conformance/proposal.md) · [tasks](changes/archive/2026-12-09-verify-sandbox-runtime-conformance/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#verify-sandbox-runtime-conformance)
- [verify-semantic-conformance-evidence](changes/archive/2026-12-09-verify-semantic-conformance-evidence/proposal.md) · [tasks](changes/archive/2026-12-09-verify-semantic-conformance-evidence/tasks.md) · [sprint plan](../docs/sprints/plans/active-runtime-evidence.md#verify-semantic-conformance-evidence)

## Archived changes

**67 archived changes**

Archives preserve the recorded proposals and their historical evidence. Archive placement does not independently prove production acceptance.

- [2026-11-06-aiggp-03-prompt-injection-defense](changes/archive/2026-11-06-aiggp-03-prompt-injection-defense/proposal.md)
- [2026-11-06-aiggp-04-semantic-content-filtering](changes/archive/2026-11-06-aiggp-04-semantic-content-filtering/proposal.md)
- [2026-11-06-aiggp-05-runtime-sandbox-isolation](changes/archive/2026-11-06-aiggp-05-runtime-sandbox-isolation/proposal.md)
- [2026-11-06-aiggp-06-indirect-injection-provenance](changes/archive/2026-11-06-aiggp-06-indirect-injection-provenance/proposal.md)
- [2026-11-25-align-legacy-ci-go-toolchains](changes/archive/2026-11-25-align-legacy-ci-go-toolchains/proposal.md)
- [2026-11-25-arc01-archive-reference-provenance](changes/archive/2026-11-25-arc01-archive-reference-provenance/proposal.md)
- [2026-11-25-docker-tpl33-bound-build-context](changes/archive/2026-11-25-docker-tpl33-bound-build-context/proposal.md)
- [2026-11-25-encode-postgres-connection-credentials](changes/archive/2026-11-25-encode-postgres-connection-credentials/proposal.md)
- [2026-11-25-fix-commit-attribution-record-parsing](changes/archive/2026-11-25-fix-commit-attribution-record-parsing/proposal.md)
- [2026-11-25-fix-gitlab-requirements-inputs](changes/archive/2026-11-25-fix-gitlab-requirements-inputs/proposal.md)
- [2026-11-25-fix-regression-guard-step-output](changes/archive/2026-11-25-fix-regression-guard-step-output/proposal.md)
- [2026-11-25-fix-windsurf-single-skill-target](changes/archive/2026-11-25-fix-windsurf-single-skill-target/proposal.md)
- [2026-11-25-ide01-initialize-vscode-client](changes/archive/2026-11-25-ide01-initialize-vscode-client/proposal.md)
- [2026-11-25-ide02-align-ide-rest-endpoint](changes/archive/2026-11-25-ide02-align-ide-rest-endpoint/proposal.md)
- [2026-11-25-inv01-canonical-openspec-inventory](changes/archive/2026-11-25-inv01-canonical-openspec-inventory/proposal.md)
- [2026-11-25-isolate-gitleaks-runner-install](changes/archive/2026-11-25-isolate-gitleaks-runner-install/proposal.md)
- [2026-11-25-make-permission-tests-umask-independent](changes/archive/2026-11-25-make-permission-tests-umask-independent/proposal.md)
- [2026-11-25-normalize-audit-proposal-text](changes/archive/2026-11-25-normalize-audit-proposal-text/proposal.md)
- [2026-11-25-pkg01-declare-pi-mcp-sdk-dev-dependency](changes/archive/2026-11-25-pkg01-declare-pi-mcp-sdk-dev-dependency/proposal.md)
- [2026-11-25-preserve-hidden-agent-install-paths](changes/archive/2026-11-25-preserve-hidden-agent-install-paths/proposal.md)
- [2026-11-25-qa01-openspec-strict-scenario-structure](changes/archive/2026-11-25-qa01-openspec-strict-scenario-structure/proposal.md)
- [2026-11-25-qa05-source-reachable-go-toolchain-remediation](changes/archive/2026-11-25-qa05-source-reachable-go-toolchain-remediation/proposal.md)
- [2026-11-25-reconcile-platform-current-state](changes/archive/2026-11-25-reconcile-platform-current-state/proposal.md)
- [2026-11-25-register-root-python-test-suite](changes/archive/2026-11-25-register-root-python-test-suite/proposal.md)
- [2026-11-25-regression-tpl32-committed-diff-coverage](changes/archive/2026-11-25-regression-tpl32-committed-diff-coverage/proposal.md)
- [2026-11-25-repair-laptop-docker-compose](changes/archive/2026-11-25-repair-laptop-docker-compose/proposal.md)
- [2026-11-25-repair-validation-regex-cache-concurrency](changes/archive/2026-11-25-repair-validation-regex-cache-concurrency/proposal.md)
- [2026-11-25-restore-vscode-extension-lint-config](changes/archive/2026-11-25-restore-vscode-extension-lint-config/proposal.md)
- [2026-11-25-use-timezone-aware-python-utc](changes/archive/2026-11-25-use-timezone-aware-python-utc/proposal.md)
- [2026-11-25-verify-draft-workflows-locally](changes/archive/2026-11-25-verify-draft-workflows-locally/proposal.md)
- [2026-11-26-go-tpl34-automate-source-advisory-checks](changes/archive/2026-11-26-go-tpl34-automate-source-advisory-checks/proposal.md)
- [2026-11-26-ide03-align-selection-payload](changes/archive/2026-11-26-ide03-align-selection-payload/proposal.md)
- [2026-11-26-legacy01-stale-numbered-design-claims](changes/archive/2026-11-26-legacy01-stale-numbered-design-claims/proposal.md)
- [2026-11-26-package-team-cli-python-backend](changes/archive/2026-11-26-package-team-cli-python-backend/proposal.md)
- [2026-11-26-pkg02-align-pi-package-name](changes/archive/2026-11-26-pkg02-align-pi-package-name/proposal.md)
- [2026-11-26-tpl55-reconcile-audit-work-item-identifiers](changes/archive/2026-11-26-tpl55-reconcile-audit-work-item-identifiers/proposal.md)
- [2026-12-02-release-tpl35-publish-approved-main](changes/archive/2026-12-02-release-tpl35-publish-approved-main/proposal.md)
- [2026-12-04-ide03-jetbrains-runtime-followup](changes/archive/2026-12-04-ide03-jetbrains-runtime-followup/proposal.md)
- [2026-12-04-reconcile-team-cli-output-contract](changes/archive/2026-12-04-reconcile-team-cli-output-contract/proposal.md)
- [2026-12-04-tpl52-enforce-optional-surface-authorization](changes/archive/2026-12-04-tpl52-enforce-optional-surface-authorization/proposal.md)
- [2026-12-07-digest-followups](changes/archive/2026-12-07-digest-followups/proposal.md)
- [2026-12-09-assess-business-readiness](changes/archive/2026-12-09-assess-business-readiness/proposal.md)
- [2026-12-09-audit-javascript-dev-dependencies](changes/archive/2026-12-09-audit-javascript-dev-dependencies/proposal.md)
- [2026-12-09-bind-assembly-to-runtime-evidence](changes/archive/2026-12-09-bind-assembly-to-runtime-evidence/proposal.md)
- [2026-12-09-bind-decision-evidence-context](changes/archive/2026-12-09-bind-decision-evidence-context/proposal.md)
- [2026-12-09-dep01-render-kubernetes-profile](changes/archive/2026-12-09-dep01-render-kubernetes-profile/proposal.md)
- [2026-12-09-dep02-reconcile-production-guide](changes/archive/2026-12-09-dep02-reconcile-production-guide/proposal.md)
- [2026-12-09-implement-semantic-redaction-evidence](changes/archive/2026-12-09-implement-semantic-redaction-evidence/proposal.md)
- [2026-12-09-ops01-approve-rollout-inventory](changes/archive/2026-12-09-ops01-approve-rollout-inventory/proposal.md)
- [2026-12-09-ops02-verify-external-consumer](changes/archive/2026-12-09-ops02-verify-external-consumer/proposal.md)
- [2026-12-09-ops03-verify-multi-instance-revocation](changes/archive/2026-12-09-ops03-verify-multi-instance-revocation/proposal.md)
- [2026-12-09-ops04-rehearse-operational-recovery](changes/archive/2026-12-09-ops04-rehearse-operational-recovery/proposal.md)
- [2026-12-09-qualify-ci-environment-and-mcp-client](changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/proposal.md)
- [2026-12-09-qualify-jetbrains-plugin-compatibility](changes/archive/2026-12-09-qualify-jetbrains-plugin-compatibility/proposal.md)
- [2026-12-09-reconcile-devgate-pin-ownership](changes/archive/2026-12-09-reconcile-devgate-pin-ownership/proposal.md)
- [2026-12-09-release-gate-conformance-reports](changes/archive/2026-12-09-release-gate-conformance-reports/proposal.md)
- [2026-12-09-tpl43-windows-cold-start-acceptance](changes/archive/2026-12-09-tpl43-windows-cold-start-acceptance/proposal.md)
- [2026-12-09-tpl44-pi-consumer-runtime-evidence](changes/archive/2026-12-09-tpl44-pi-consumer-runtime-evidence/proposal.md)
- [2026-12-09-tpl45-policy-pack-activation-evidence](changes/archive/2026-12-09-tpl45-policy-pack-activation-evidence/proposal.md)
- [2026-12-09-tpl46-multi-agent-enforcement-evidence](changes/archive/2026-12-09-tpl46-multi-agent-enforcement-evidence/proposal.md)
- [2026-12-09-tpl47-compliance-live-probe-evidence](changes/archive/2026-12-09-tpl47-compliance-live-probe-evidence/proposal.md)
- [2026-12-09-tpl53-qualify-mcp-session-topology](changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/proposal.md)
- [2026-12-09-tpl54-qualify-organization-scoped-documents](changes/archive/2026-12-09-tpl54-qualify-organization-scoped-documents/proposal.md)
- [2026-12-09-trace-action-and-ingress-boundaries](changes/archive/2026-12-09-trace-action-and-ingress-boundaries/proposal.md)
- [2026-12-09-verify-sandbox-runtime-conformance](changes/archive/2026-12-09-verify-sandbox-runtime-conformance/proposal.md)
- [2026-12-09-verify-semantic-conformance-evidence](changes/archive/2026-12-09-verify-semantic-conformance-evidence/proposal.md)
- [2026-12-10-realize-agt-evidence-records](changes/archive/2026-12-10-realize-agt-evidence-records/proposal.md)

## Audit records

These are dated snapshots; newer specifications or evidence may supersede their observations.

- [2026-11-25-openspec-traceability](audits/2026-11-25-openspec-traceability.md)
- [2026-11-25-qa-and-gap-review](audits/2026-11-25-qa-and-gap-review.md)
- [2026-11-25-template-delivered-code-audit](audits/2026-11-25-template-delivered-code-audit.md)
- [2026-11-25-template-future-integration-audit](audits/2026-11-25-template-future-integration-audit.md)
- [2026-11-25-template-gap-register](audits/2026-11-25-template-gap-register.md)
- [2026-11-25-template-open-closed-coded](audits/2026-11-25-template-open-closed-coded.md)
- [2026-11-25-template-qa-reaudit](audits/2026-11-25-template-qa-reaudit.md)
- [2026-11-25-template-requirement-trace](audits/2026-11-25-template-requirement-trace.md)
- [2026-11-25-template-verification-queue](audits/2026-11-25-template-verification-queue.md)
- [Superseded audit proposals](audits/superseded-changes/README.md)
