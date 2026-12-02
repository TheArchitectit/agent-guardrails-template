# Tasks

## 1. Establish the parity contract

- [x] 1.1 Inventory every deterministic check in the nine workflows and map it to a local command and hosted/self-hosted job; record prerequisites, supported versions, event-only behavior, and artifact-only behavior. See [parity matrix](parity-matrix.md); the named security rows have [three-environment receipts](security-row-parity.md).
- [x] 1.2 Run the exact `CI_RUNNER_LABELS` unset fallback expression in an isolated public GitHub repository and verify the assigned runner is GitHub-hosted `ubuntu-latest`; receipt: [`evidence.md`](evidence.md).
- [ ] 1.3 Exercise the configured `CI_RUNNER_LABELS` value on the registered CI-HOST-A pool and verify fork pull requests remain ineligible for private-runner assignment. Retain the static R19-13 tests and trusted-main checks. [CI-HOST-A results and outstanding fork evidence](runner-and-context-evidence.md#configured-runner-and-fork-pr-evidence)
- [x] 1.4 Reconcile local, GitHub-hosted, and CI-HOST-A check results. Add missing parity commands only where the source workflows require them. Preserve GitHub-only event comments, artifacts, attestations, and publication semantics. [Parity evidence](task-1.4b-parity-evidence.md)
  - [x] 1.4a Run all 29 named security checks on the same checkout locally on LAB-HOST-5, on default GitHub-hosted Linux, and on CI-HOST-A. Match every row, package, test, subtest, and outcome. [Results and job logs](security-row-parity.md)
  - [x] 1.4b Reconcile the other deterministic gates and document any outstanding local advisory differences listed in the [parity matrix](parity-matrix.md). [GitHub-hosted, CI-HOST-A, and LAB-HOST-5 evidence](task-1.4b-parity-evidence.md)
- [x] 1.5 Qualify synthetic context isolation on LAB-HOST-3, LAB-HOST-4, and LAB-HOST-5 in unique temporary paths. All three Docker clients passed the exclusion and required-input checks through a loopback receiver. [Host logs and checksums](runner-and-context-evidence.md#docker-build-context-on-the-three-lab-hosts)

## 2. Build and exercise the real MCP image

- [x] 2.1 Build the production `mcp-server/deploy/Dockerfile` from the reviewed source commit in a disposable engine and record the image digest and builder/runtime versions; see [LAB-HOST-5 evidence](evidence.md).
- [x] 2.2 Start the built image using the supported MCP transport and connect with an actual Codex MCP client. Verify `initialize`, `tools/list`, and one benign `tools/call`; record Codex version, negotiated protocol, tool name, redacted result summary, image digest, and exit status; see [LAB-HOST-5 evidence](evidence.md).
- [ ] 2.3 Verify the same documented build/client flow in local, GitHub-hosted, and registered self-hosted environments, or record a specific unavailable prerequisite without treating that environment as passed.
- [ ] 2.4 Review logs and image contents for synthetic secret leakage and unintended build-context files. Remove only disposable images and fixtures created by this qualification.
- [x] 2.5 Wire deterministic exact-image MCP protocol acceptance to each candidate build through the pinned public reusable workflow and fixed client. Publish signed SHA- and digest-bound results, including terminal failure receipts; fail the lab job when required configuration is absent and skip private execution for fork pull requests. Unattended builds never invoke model-backed Codex calls.

## 3. Document and review

- [x] 3.1 Prepare the user-facing workflow guide with trigger scope, workflow responsibilities, runner selection, fork protection, local counterparts, and CI-only evidence.
- [ ] 3.2 Independently review all receipts and the parity matrix, run the pinned strict OpenSpec validator and relevant repository gates, then archive only when every required scenario is evidenced.
