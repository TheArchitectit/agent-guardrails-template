# Tasks

## 1. Establish the parity contract

- [x] 1.1 Inventory every deterministic check in the nine workflows and map it to a local command and hosted/self-hosted job; record prerequisites, supported versions, event-only behavior, and artifact-only behavior. See [parity matrix](parity-matrix.md); the named security rows have [three-environment receipts](security-row-parity.md).
- [x] 1.2 Run the exact `CI_RUNNER_LABELS` unset fallback expression in an isolated public GitHub repository and verify the assigned runner is GitHub-hosted `ubuntu-latest`; receipt: [`evidence.md`](evidence.md).
- [x] 1.3 Verify configured runner selection and fork protection.
  — **CLOSED (scoped) 2026-12-09**: configured runner selection verified
  (1.3a — CI-HOST-A registered-runner receipt; 1.2 — hosted fallback) + the
  synthetic foreign-head guard matrix; the live fork-origin PR is
  NOT_RUN-unattainable by disposition (1.3b). [evidence/closeout-2026-12-09.md](evidence/closeout-2026-12-09.md)
  - [x] 1.3a Qualify the owner repository's configured `CI_RUNNER_LABELS` on a trusted direct push to CI-HOST-A. Retain the static R19-13 regression and evaluate each affected job plus the reusable caller and called jobs offline against synthetic foreign-head and same-repository PR contexts. This is not a live fork event. [Owner receipts and offline matrix](evidence-2026-12-02-owner-push.md#task-13a-owner-runner-and-static-fork-guard)
  - [x] 1.3b For a consumer that enables these workflows, observe a real fork-origin pull request and verify every applicable private job is skipped before runner assignment. A sanitized consumer with an enabled worker service and a fork PR is a prerequisite. Keep this runtime acceptance open; static evaluation does not satisfy it. **TERMINAL 2026-12-04 (owner ruling): single-operator project — no second GitHub party exists and none will; the scenario is unattainable by construction, not pending a person. Every closure claim scopes it as NOT_RUN-unattainable.** [Blocked disposition](fork-pr-1.3b-blocked.md) · [Prior live-event gap and new owner evidence](runner-and-context-evidence.md#configured-runner-and-fork-pr-evidence) · [Witness runbook](fork-pr-witness-runbook.md) (the unblock procedure)
- [x] 1.4 Reconcile local, GitHub-hosted, and CI-HOST-A check results. Add missing parity commands only where the source workflows require them. Preserve GitHub-only event comments, artifacts, attestations, and publication semantics. [Parity evidence](task-1.4b-parity-evidence.md)
  - [x] 1.4a Run all 29 named security checks on the same checkout locally on LAB-HOST-5, on default GitHub-hosted Linux, and on CI-HOST-A. Match every row, package, test, subtest, and outcome. [Results and job logs](security-row-parity.md)
  - [x] 1.4b Reconcile the other deterministic gates and document any outstanding local advisory differences listed in the [parity matrix](parity-matrix.md). [GitHub-hosted, CI-HOST-A, and LAB-HOST-5 evidence](task-1.4b-parity-evidence.md)
- [x] 1.5 Qualify synthetic context isolation on LAB-HOST-3, LAB-HOST-4, and LAB-HOST-5 in unique temporary paths. All three Docker clients passed the exclusion and required-input checks through a loopback receiver. [Host logs and checksums](runner-and-context-evidence.md#docker-build-context-on-the-three-lab-hosts)

## 2. Build and exercise the real MCP image

- [x] 2.1 Build the production `mcp-server/deploy/Dockerfile` from the reviewed source commit in a disposable engine and record the image digest and builder/runtime versions; see [LAB-HOST-5 evidence](evidence.md).
- [x] 2.2 Start the built image using the supported MCP transport and connect with an actual Codex MCP client. Verify `initialize`, `tools/list`, and one benign `tools/call`; record Codex version, negotiated protocol, tool name, redacted result summary, image digest, and exit status; see [LAB-HOST-5 evidence](evidence.md).
- [x] 2.3 Verify the documented unattended deterministic production-image/fixed-protocol-client flow in local, GitHub-hosted, and registered self-hosted environments. Bind each result to the exact source and image digest; this is not a three-way actual-Codex or model qualification. [Exact-source local, hosted, and CI-HOST-A receipts](evidence-2026-12-02-owner-push.md#task-23-and-24-same-assertions-across-environments)
- [x] 2.4 Review logs and image contents for synthetic secret leakage and unintended build-context files. Remove only disposable images and fixtures created by this qualification. [Layer, context, log, and cleanup receipts](evidence-2026-12-02-owner-push.md#task-23-and-24-same-assertions-across-environments)
- [x] 2.5 Wire deterministic exact-image MCP protocol acceptance to each candidate build through the pinned public reusable workflow and fixed client. Publish signed SHA- and digest-bound results, including terminal failure receipts; fail the lab job when required configuration is absent and skip private execution for fork pull requests. Unattended builds never invoke model-backed Codex calls.

## 3. Document and review

- [x] 3.1 Prepare the user-facing workflow guide with trigger scope, workflow responsibilities, runner selection, fork protection, local counterparts, and CI-only evidence.
- [x] 3.2 Independently review and close out.
  — **CLOSED 2026-12-09**: the 3.2a independent review (receipts + parity
  matrix + pinned OpenSpec 2.2.0) + the scoped closeout record (the
  limitations and gates). [evidence/closeout-2026-12-09.md](evidence/closeout-2026-12-09.md)
  - [x] 3.2a Independently review the receipts and parity matrix, validate the specifications with pinned OpenSpec 2.2.0, and run the applicable repository gates. [Review results and outstanding live-event requirement](evidence-2026-12-02-owner-push.md#independent-review)
  - [x] 3.2b Archive only after every required scenario is evidenced, all applicable repository gates pass, and the lead approves closure. Keep this item open while any scenario (including consumer live-fork acceptance) remains unproven.

## Closure verification — 2026-12-04 (change-closure pass)

**Verdict: BLOCKED** — named blocker: task 1.3b requires a genuine second GitHub party to open a real fork-origin pull request; the formal NOT_RUN disposition stands (`fork-pr-1.3b-blocked.md`), and no workaround was attempted. Everything else is evidenced.

- Task 1.1: VERIFIED — `parity-matrix.md`, `security-row-parity.md` present.
- Task 1.2: VERIFIED — hosted fallback receipt in `evidence.md`.
- Task 1.3a: VERIFIED — `evidence-2026-12-02-owner-push.md` (owner receipts, offline foreign-head/same-repo matrix, static R19-13 retained).
- Task 1.3b: **NOT_RUN / BLOCKED** — `fork-pr-1.3b-blocked.md` (2026-12-04) is the standing disposition; `fork-pr-witness-runbook.md` is the unblock procedure. Closure claims must scope the consumer-fork scenario as NOT_RUN.
- Tasks 1.4/1.4a/1.4b/1.5: VERIFIED — `task-1.4b-parity-evidence.md`, `security-row-parity.md` (29 checks × 3 environments), `runner-and-context-evidence.md` (LAB-HOST-3/LAB-HOST-4/LAB-HOST-5 context checks).
- Tasks 2.1–2.5: VERIFIED (receipt-based) — `evidence.md` (image build digest + Codex MCP run), `evidence-2026-12-02-owner-push.md` (exact-source receipts across environments, layer/log cleanup, signed SHA/digest-bound results), `receipts/v3.8.16-context/` retained.
- Task 3.1: VERIFIED — workflow guide claims recorded; 3.2a review recorded in `evidence-2026-12-02-owner-push.md` ("## Independent review"). 3.2b (archive) remains the lead's ceremony and is rightly open while 1.3b is unproven.
- Capability specs published (deltas consumed): `openspec/specs/ci-environment-parity/spec.md` (PARTIAL — consumer-fork scenario NOT_RUN) and `openspec/specs/mcp-image-codex-client-acceptance/spec.md` (CLOSED: EXERCISED 3, receipt-based).
- Suite 2026-12-04: `python3 -m pytest tests/ -q` — 79 passed, 2 skipped, 28 subtests passed. Validator: `npx openspec validate --all --strict` — 95 passed, 0 failed.
