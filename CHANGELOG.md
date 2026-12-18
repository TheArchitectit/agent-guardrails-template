# Changelog

All notable changes to the Agent Guardrails Template will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

---

## [Unreleased]

## [3.8.30] - 2026-12-18

### Fixed

- Regression Guard's report step stripped the gate-report summary that follows the JSON document, so `jq` no longer fails on every pull_request run.
- The Codex stdio working-directory helper landed with a behavioral test, a `tests/regression/` guard and its checksum manifest entries.

## [3.8.29] - 2026-12-17

CI repair: pinned Node setup for the suite-prerequisite jobs on the CI-HOST-B
lanes, fleet identifiers scrubbed from two entry-point docs, and the
mutation-harness budget corrected. Guards, proof ledger and checksums
unchanged in substance.

## [3.8.28] - 2026-12-17

Fleet-gate sync and CI repair release: the vendored AIGGP suite and every
checkout pin move to `e2bca085`; the missing regression modules are restored;
semantic/evidence/NOT_RUN wiring, the worker-capable runner route, the LAB-HOST-5
admission-policy pin and the offline guest base (Go 1.26.12, x/net 0.65.0)
are updated; the Local CI parity job installs the declared suite
prerequisites. Per-build acceptance now passes with a signed receipt.

### Changed

- **AIGGP pin bump -> e2bca085 (the current fleet gates)** - the vendored
  openspec gate suite is re-vendored from AIGGP
  `e2bca085d44a5e2b45cae68745f8ce9390388781`: `guardrails-scan.mjs` (the
  credential-example and plural `exclude_globs` fixes), `regression_check.py`
  and its split modules (`regression_audit`/`regression_sizes`/
  `regression_diff`/`regression_patterns` now ship - the b1d6612 re-vendor
  omitted them), `check_corruption.py` (upstream repo-relative path
  normalisation), `spec_gap_scan.py`, `spec_index.py`, `spec_state_gate.py`
  and `gate_coverage_check.py`. The CI checkout pin
  (`.github/actions/verify-approved-aiggp/action.yml`),
  `scripts/run_local_ci.sh` and `docs/ci/local-validation.md` move to the
  same SHA. `CHECKSUMS.sha256` is regenerated (134 entries) and the proof
  ledger is rebuilt: 136 requirements, 120 proven, 16 unproven in the ledger
  (13 of them gap-manifest-proven; 3 are the recorded absences accepted in
  `.guardrails/openspec-gate-debt.json`).

### Fixed

- **Per-build acceptance is pinned to the worker-capable runner** - the
  `CI_RUNNER_LABELS` pool gained ci-host-b lane replicas that share the
  `guardrails-ci-host-a` label but have no `guardrails-lab-host-5-worker` service and no
  service map. Run 50142460138 landed on `ci-host-a-ci-host-b-guardrails-r2` and failed
  with `service 'guardrails-lab-host-5-worker' unknown or hub unreachable`. The
  reusable `guardrails-build.yml` now accepts a `runner_labels` input, the
  canonical callers pass
  `["self-hosted","Linux","X64","guardrails-worker"]`, and the placement check
  refuses the ci-host-b lane names for this job. The variable and every other job
  keep the full pool. `check_runner_isolation.py` (R19-13) rejects a worker
  call that omits the capability label and confines the worker selector to the
  canonical reusable workflow; `CHECKSUMS.sha256` and the proof ledger are
  rebuilt for the changed scripts.
- **Post-sync CI reds at `a7780a1`** - the first push after the e2bca085 sync
  exposed independent defects; each is fixed at its cause:
  - **Verify approved AIGGP / the proof gate** ran
    `.devgate/scripts/openspec_proof_gate.py --check` directly, which cannot
    read the consumer's declared absences, so the three recorded absences in
    `.guardrails/openspec-gate-debt.json` failed every workflow. The action now
    compares the vendored gate's bytes with the checkout and runs the gate
    through `scripts/run_gate_suite.py --gate proof-gate`: the same gate, with
    the declared, owner-named debt ratcheted (it may shrink, never grow), and
    any undeclared failure still fails the step.
  - **AIGGP OpenSpec Gates semantic-scan** - a second `npm install` pruned the
    TypeScript compiler that the first one installed, so the gate could not
    evaluate 44 TS/JS files. The two pinned packages now install in one
    command.
  - **AIGGP OpenSpec Gates evidence-claim** - the workflow extracted the
    gitleaks binary into the checkout; the gate read it as a source file and
    reported binary strings as bare markers. Every downloaded byte now stays
    in `$RUNNER_TEMP`.
  - **AIGGP OpenSpec Gates verdict** - the NOT_RUN monitor ran around the
    suite runner, so its manifest gate never recorded a verdict and every run
    ended with "NOTHING SCANNED for 1 gate(s)". It now runs through the runner
    (with `--require-owner`) and the summary sees all 30 gates.
  - **Trusted Main Validation / Team Validation Python suites** - the charset
    control required a `.devgate` checkout that exists only inside the verify
    action, and the VS Code linting control ran without the extension's
    locked devDependencies. The control now runs the vendored charset gate
    after asserting its sha256 against `CHECKSUMS.sha256`, and the suite
    installs `ide/vscode-extension` from `package-lock.json` before pytest.
- **Per-build acceptance on the ci-host-b lane** - the placement check accepted
  only the ci-host-a runner names, so the reviewed `ci-host-a-ci-host-b-guardrails-r2`
  replica failed closed. The allowlist now names the ci-host-b lane's base and
  replica spellings from infra-info's `ci-host-b-lane-runner-start.sh`; all other
  names still fail. The reusable workflow pin in the callers moves to the
  commit carrying this fix.
- **Go Source Advisory Gate** - the 2026-12-08 advisory batch made Go 1.26.11
  source-reachable again (24 source-call-path findings). `go.mod` moves to Go
  1.26.12 and `golang.org/x/net` 0.65.0; the re-scan reports zero
  source-reachable and zero imported-package findings, with one recorded
  module-only residual (GO-2026-6911). The QA-05 evidence, the Docker builder
  pin (`golang:1.26.12-alpine`) and the image registry move with it.
- **The regression gate runs again** - the b1d6612 re-vendor refreshed
  `regression_check.py` but never copied the sibling modules it imports, so
  the gate died on import and its tests could not run. The modules ship now;
  the CI-range guard (REGRESSION-GUARD-COMMITTED-DIFF-01: missing,
  unresolvable, shallow, ambiguous, empty, or non-ancestor endpoints fail
  closed) is restored in `scripts/regression_ci_range.py`, which the upstream
  split-module rewrite had dropped. The human-readable reports moved to
  `scripts/regression_report.py` to keep `regression_check.py` under the
  500-line hard limit (494 lines).
- **check_corruption's relative-path crash** - e2bca085 normalises paths
  before the skip-dir filter; the d7cc594d spelling called
  `Path(f).relative_to(root)` on git's already-relative paths and raised
  ValueError on every tree (reproduced in AIGGP itself).
- **The charset standard applies to the vendored scanner** - the status
  emoji in `regression_check.py`'s report are replaced with the ASCII words
  BLOCKED/WARNING/FILE, and the stale charset-baseline row for the file is
  removed (the ratchet tightens, never grows).
- **The NOT_RUN monitor reads a real verdict log** - `run_gate_suite.py`
  records each gate's `gate-report:` lines to
  `$RUNNER_TEMP/gate-verdicts.log` (or a gitignored local file) and points
  the manifest's `not-run-monitor` gate at it, so the workflow's monitor step
  has the log it reads. `--reset` clears the log with the run state.
- **Evidence-claim exemption** - `scripts/guardrails-scan.mjs` joins the
  reviewed allowlist: its comment names the TODO/FIXME marker words it
  detects, which is detector documentation, not an unimplemented body.
- **Tests follow the vendored APIs** - `tests/test_regression_check.py` runs
  each scenario through a temporary consumer-layout checkout (the gate
  resolves its root by layout, not cwd);
  `scripts/test_regression_check_file_glob.py` uses the shared
  `rules_for_file` scoping and the shared `*`-crosses-separators scanner
  contract.

## [3.8.27] - 2026-12-10

### Changed

- **The claim-vs-tree honesty pass, pin -> 51344d21** — the closure states
  are honest (EXERCISED only where tests are bound; WIRED where only the
  implementation exists), the report says BOUND not proven, and the
  auditor + binder land with the DevGate pin.

## [3.8.26] - 2026-12-10


### Changed

- **The DevGate pin bump -> 8ca00334** — every gate is a script reporting
  through the uniform report (gate-script-01 + gate-report-01..03).

## [3.8.25] - 2026-12-10


### Changed

- **The DevGate pin bump -> fc1bf5e6 (the uniform gate report)** — every
  gate reports the same way and every PASS binds its subject + standard
  sha256 (gate-report-01..03). The 24 census gates adopt it.

## [3.8.24] - 2026-12-10


### Fixed

- **The agent-run truth bindings (rule-proof-05..06), pin -> c80cffb6** —
  the gap entries' citations are content-bound (each artifact now names its
  requirement ids — the document-side marker) and the manifest carries the
  audit role's sealed acceptance claim (state VERIFIED with an independent
  verification record, bound to the entries digest; the claim ladder
  rejects self-certification). The 11 entries: the S4 terminus closeout, the
  tpl43 launcher (a PS1 comment), the tpl44/45/46 evidence records, and the
  tpl47 measured report (a requirements field) each name their ids; all
  entries re-pinned; the acceptance sealed (11 verified).

## [3.8.23] - 2026-12-10

### Changed

- **The DevGate pin bump -> ee7844aa (the tightened openspec proof gate)** —
  the 2026-12-10 vacuous-green review closed five proof-gate vectors (the
  empty scan exited green; a recorded absence counted as a proof; a circular
  proof; a sha-less implementation entry; no behavioral suite) and published
  rule-proof-01..04 as the openspec-proof-gate capability. This repo's gap
  manifest is verified compatible: every entry binds its bytes, no circular
  paths, no recorded absences.

## [3.8.22] - 2026-12-10

### Added

- **The AGT evidence records realized (11 items)** — the proof-realization
  program's AGT wave (`realize-agt-evidence-records`, archived 2026-12-10):
  the eleven recorded-absence gap entries convert to implementation entries
  pinning the evidence records the 2026-12-09 qualification packages already
  carried (the S4 terminus closeout, the Pi consumer runtime, the policy-pack
  activation, the multi-agent enforcement, the EU AI Act measured report) and
  the tpl-43 launcher (`scripts/start-laptop-pilot.ps1`). **AGT 11/11 with
  zero recorded absences**; `openspec validate --all --strict` 69/69. The
  traceability ratchet reads 0/11 (the entries are gap-proven, not
  source-proven — advisory, recorded in the package).

### Fixed

- **The reusable-workflow pins bumped e9f49cf → a445b55** (the three callers:
  guardrails-build-call.yml, team-validation.yml, team-validation-fleet.yml).
  The per-build acceptance at d838eef landed on `ci-host-a-guardrails-spare4` and
  the e9f49cf-era placement regex (`spare[12]`) rejected it — a445b55 carries
  the spare-pool-growth fix (`spare[0-9]`) + the bounded mutation-kill
  harness. The Team Validation mutation-kill red at d838eef (a build failure
  in the 07:29 runner-disk-full window) rides the same bounded harness.
- **The canonical pin record rotated with the callers** — two records enforce
  the approved pin: the R19-13 runner-trust gate (scripts/check_runner_isolation.py
  `REUSABLE_CALL_PIN`) and the lab-host-5 worker policy
  (/etc/guardrails-build-worker/policy.json `reusable_workflow_sha`/`ref`).
  The policy rotation is the HTTP 401 the per-build acceptance hit once
  placement passed: the worker's OIDC verification compares the token's
  `job_workflow_sha` claim against the policy's recorded SHA — the a445b55
  callers were rejected until the policy moved with them (backup:
  policy.json.bak-e9f49cf).

## [3.8.21] - 2026-12-09

### Added

- The 2026-12-09 closure wave: 24 change packages archived with their
  behavioral evidence — the adopted access profile (the resource-token gate +
  the exact-action authority + the dispatch wiring), the platform-readiness
  closeout (the owner-queued dispositions), the RUN/TPL runtime battery
  (the sandbox conformance + the hermetic verifier, the semantic conformance
  fixtures, the action/ingress trace, the decision-evidence context binding,
  the assembly-to-runtime binding), the multi-agent enforcement + policy-pack
  activation + compliance live-probe evidence, the Pi consumer runtime
  fixture, the ops drills (the multi-instance revocation bound <=12s + the
  operational recovery rehearsal), the deployment pair (the k8s profile
  render + the disposable k3d cluster run + the production guide
  reconciliation), the JetBrains verification (verifyPlugin PASS), the
  pin-ownership + session-topology + digest follow-ups, and the audit-js
  dispositions.

### Changed

- The doc-links reconciliation (the archive-move link sweep — 1992/1992
  internal links resolve).
- The jetbrains plugin build (the pluginVerifier() dependency + the
  pluginVerification.ides block the verification exercise exposed).
- The business-readiness terminus: the S4 closeout record (the gates + the
  independent review + the reconciliation; the accepted class stays with the
  owner until the adopter evidence/owner decisions exist).

## [3.8.20] - 2026-12-06

### Added

- Publish 21 canonical capability specifications and triage 27 existing change
  packages. Add a fork-PR witness runbook, business-readiness gap assessment,
  and MCP revocation handoff materials that keep unverified work explicit.
- Add an MCP regression asserting that a request rejected after revocation
  produces no second tool effect.

### Changed

- Update the Guardrails CI runner check to accept the reviewed self-hosted
  runner pool as it grows, and bound the mutation-kill harness.

### Archive ceremony (2026-12-04)

- Archived three closure-evidenced change packages with `--skip-specs`
  (their deltas were already consumed by publication): `ide03-jetbrains-runtime-followup`,
  `reconcile-team-cli-output-contract`,
  `tpl52-enforce-optional-surface-authorization`. Review evidence = the
  2026-12-04 change-closure pass (named tests re-run PASS, receipts in each
  archived package).
- OpenSpec index: 40 archived changes; canonical spec census unchanged
  (68 specs — CLOSED 24 | PARTIAL 2 | OPEN 15 | UNKNOWN 27).

## [3.8.19] - 2026-12-02

### Documentation

- Record the production MCP image builds and deterministic protocol checks on
  LAB-HOST-5, GitHub-hosted Linux, and the CI-HOST-A CI path into an isolated LAB-HOST-5 VM.
- Link the LAB-HOST-5 review of synthetic markers in the final image layers and
  logs, and the offline fork-guard results for the private runner fleet.
  The OpenSpec tracks the outstanding live consumer fork check.

## [3.8.18] - 2026-12-02

### Documentation

- Reconcile task 1.4b local, GitHub-hosted, and CI-HOST-A check coverage, with
  exact-source advisory and deterministic-gate evidence.

## [3.8.17] - 2026-12-01

### Documentation

- Record the Docker CLI build-context test on LAB-HOST-3, LAB-HOST-4, and LAB-HOST-5 with
  per-host logs and checksums for the v3.8.16 source.
- Link the CI-HOST-A trusted-main isolation check and Go advisory results. The
  qualification record identifies the fork PR and advisory evidence still
  needed to complete the cross-environment review.

## [3.8.16] - 2026-12-01

### Added

- Run all 29 named Team Validation security checks from a local checkout, or
  select a single job by name. The command uses the packages, filters, and
  CLI checks in the GitHub Actions workflow.
- Credential issuance reports each verified Go test identity so reviewers
  can compare the results across local, hosted, and self-hosted runs.
- The OpenSpec index links the release evidence for v3.8.15.

## [3.8.15] - 2026-11-27

### Added

- Guardrails CI builds and exercises the production MCP image on LAB-HOST-5 from
  each trusted candidate. The CI-HOST-A job verifies its signed source, image,
  protocol and cleanup receipt. Codex client testing is available on demand.
- The OpenSpec index links the qualification evidence and sprint plans with
  role assignments, model choices and time estimates.

## [3.8.14] - 2026-11-27

### Changed

- Local CI also runs the documentation and Go advisory gates, the team CLI
  smoke checks, and the Docker client context-transport test. A separate local
  event command runs secret and lint checks against an explicit push or PR
  commit range. GitHub event actions, artifacts, and remote runner attestations
  remain tied to their respective CI environments.

## [3.8.13] - 2026-11-27

### Added

- **A local CI entry point.** `scripts/run_local_ci.sh` runs the declared
  Python and Go suites, Go builds, positive test floors, and selected
  regression-gate self-tests. It requires tools and a clean approved `.devgate`
  checkout to be prepared by the user; it does not install dependencies.

### Changed

- **CI runner routing is configurable.** Workflows use the repository variable
  `CI_RUNNER_LABELS` as a JSON label array, defaulting to GitHub-hosted Ubuntu.
  Repository administrators can select the CI-HOST-A runner labels. Per-job fork
  guards remain in place, and the isolation validator accepts only the
  reviewed selector or explicit CI-HOST-A labels.
- **Local Go race checks enable CGO.** The local runner sets `CGO_ENABLED=1`
  for module tests, builds, and test discovery; a C compiler is a prerequisite.

### Validation scope

- The local entry point covers declared test/build inventory and selected
  deterministic gates. It is not a replay of every GitHub Actions job. The
  engine-backed Docker/Podman context test is opt-in, and local validation does
  not provide GitHub event checks, hosted workflow results, or CI-HOST-A host
  attestation.

## [3.8.12] - 2026-11-27

### Added

- **A local Windows Docker Compose pilot.** A PowerShell setup flow now
  bootstraps the local stack, preserves user environment values during
  upgrades, and starts the versioned pilot with its shared network.
- **A process-local Kubernetes render profile.** The renderer and preflight
  validate the actual Deployment, Service, and HPA, requiring one replica,
  `Recreate`, ClusterIP routing without session affinity, and HPA bounds of
  1..1. It writes YAML only; it does not connect to or apply to a cluster.
- **MCP Docker build-context rules.** `.dockerignore` excludes Git metadata,
  environment files, caches, and other local-only files while retaining
  required build inputs. CI checks the Docker client's filtered context archive.

### Changed

- **IDE clients now share the canonical REST contract.** Saved endpoint
  overrides are honored, selection requests use the canonical payload while
  retaining legacy compatibility, and the VS Code client initializes against
  the supported endpoint.
- **Team CLI distribution and output.** The installed command now includes
  its Python backend, and JSON status and export modes follow the documented
  output contract.
- **Extension build tooling.** Pi's development test runner uses Vitest 5.1.2.
  VS Code packaging uses `@vscode/vsce` 4.1.2-4, includes the compiled
  extension entrypoint, and requires Node 22 or newer; 4.1.2-4 was a prerelease
  at verification time. The IntelliJ plugin is packaged for Java 17 and was
  verified compatible with IDEA Community builds IC-223.8836.41 and
  IC-241.19416.15; the verifier reported deprecated API uses at both builds.
- **MCP Go dependencies and advisory coverage.** Dependencies were updated to
  remediate reported source-reachable advisories, and a pinned `govulncheck`
  gate scans for future Go advisories.
- **CI test coverage.** Python suites and Go modules are discovered from the
  repository and checked against declared test floors and module toolchains.
  Each workflow also verifies the approved AIGGP revision and cleans its
  temporary checkout after the job.

### Fixed

- **Python coverage reports are retained in GitHub Actions.** Uploads fail
  visibly if the generated report is missing.
- **Optional Vision surfaces now fail closed.** Authorization is enforced for
  the optional Vision MCP and REST paths.
- **Validation cache concurrency.** The regex validation cache is safe for
  concurrent access.
- **Agent setup path preservation.** Hidden install paths and Windsurf rules
  are retained during setup.

## [3.8.11] - 2026-11-13

### Fixed

- **The docs and secret scans no longer read the pinned `.devgate` submodule.**
  On a persistent self-hosted runner, a job that checked out submodules leaves
  `.devgate` populated for later jobs. The docs link check then scanned 730
  files instead of 513 and failed on a link inside the submodule, and the
  secret pattern scan reported the submodule's synthetic canaries
  (`PLANTED_SECRET = "…"` in its own test) and `TOKEN="$APP_TOKEN"` idioms as
  template findings. Both checks now exclude `.devgate`, which is a separate
  repository with its own gates; the template's own tree is unchanged
  (995 internal links across 513 files resolve, and neither failing pattern
  matches in-tree).

## [3.8.10] - 2026-11-13

### Fixed

- **The README and release notes now name the live release.** v3.8.8 shipped
  without a `docs/releases/v3.8.8.md` note, and the README still pointed at
  v3.8.7; both are now current.
- **`VERSION` and this changelog agree with the tag.** The pinned `.devgate`
  deploy script recognises only package manifests, so tagging v3.8.9 published
  that tree without bumping `VERSION` or folding this section. v3.8.10 carries
  the same tree with the version truth corrected; no product or gate code
  differs between v3.8.9 and v3.8.10.

## [3.8.8] - 2026-11-13

### Added

- **The daily external-audit digest records now live on `main`.**
  `docs/qa/audit-digest/` carries the one-record-per-digest-day notes that had
  accumulated on the `chore/external-audit` branch since October. Documentation
  only; no gate or runtime behaviour changed.

## [3.8.7] - 2026-11-13

### Fixed

- **`Secret Validation` no longer fails on a clean scan.** The scan itself ran
  on the CI-HOST-A runner and found nothing — gitleaks logged `no leaks found`
  and exited 0 — and then `gitleaks-action`'s SARIF artifact upload threw
  `The rootDirectory: /home/runner is not a parent directory of the file:
  /_work/agent-guardrails-template/agent-guardrails-template/results.sarif`.
  The action passes `process.env.HOME` as the artifact root, which is an
  ancestor of the workspace on GitHub-hosted runners and is not on ours. The
  step now sets `GITLEAKS_ENABLE_UPLOAD_ARTIFACT: "false"`, which turns off
  exactly that upload; the scan and its `--exit-code=2` gate are unchanged and
  nothing in this repo ingests the SARIF. The first red run was `d3ec374`.
- **`Release Published` can actually publish on the fleet.** The publisher
  shelled out to `gh release create` / `gh release view`, and the CI-HOST-A
  runner image ships the Actions runner and the gate toolchain but no `gh`
  binary — the tag-triggered run for `v3.8.6` died with
  `/_work/_temp/…sh: line 50: gh: command not found` (exit 127) **after**
  writing its notes, so `v3.8.6` reached `main` tagged but unpublished.
  Publishing now uses the REST API through `python3`/`urllib` with the same
  idempotent contract: an existing release is success and its URL is printed,
  a create is followed by a read-back that must return the release, and a
  concurrent `already_exists` is treated as success.

### Changed

- `v3.8.7` carries both fixes; it does not repoint or re-create the `v3.8.6`
  tag, which stays exactly where it was published.

## [3.8.6] - 2026-11-13

### Changed

- **Every workflow runs on the repo-scoped CI-HOST-A runner.** All jobs in all
  eight workflows now target `[self-hosted, Linux, X64, guardrails-ci-host-a]`;
  no GitHub-hosted label remains. Same-repository pull requests run on the
  fleet too, behind the canonical job-level fork guard
  (`github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository`),
  which GitHub evaluates **before** assigning a runner — so a fork PR's jobs
  are skipped rather than dispatched and contributor code never executes on
  the private pool. `pull_request_target` is refused outright.
- **Spec 19 R19-13 revised to describe that posture.** The requirement now
  states that all CI MUST run on `guardrails-ci-host-a`, that same-repository PRs
  MAY run there only with the guard on every job, and that
  `pull_request_target` MUST NOT be used. The isolation clauses — clean
  checkout, no cross-repository reuse, least-privilege token, bounded
  concurrency, post-job cleanup, recorded attestation — are unchanged.
- **`check_runner_isolation.py` rewritten to enforce it.** The old gate
  required PR workflows to stay hosted and the fleet label to appear in
  exactly one file. It now requires: every job on the fleet; the contiguous
  fork guard on every job of every `pull_request` workflow (an inverted `||`
  → `&&` is not a guard); no `pull_request_target`; no expression `runs-on:`;
  the trusted workflow's `refs/heads/main` guard, least-privilege
  permissions, bounded concurrency and final cleanup; no cache, checkout
  `path:` or foreign `repository:` in **any** fleet job; and non-vacuity over
  files, PR workflows and fleet jobs. Its self-test grew from 27 to 32 cases.

### Fixed

- **Stale hosted-runner prose.** `docs/platform-current-state.md`,
  `docs/specs/19-implementation-notes.md`, `README.md`, and the comments in
  `release.yml`, `release-coverage.yml` and `regression-guard.yml` still said
  PRs and forks ran on GitHub-hosted runners. They now describe the actual
  routing and guard.

## [3.8.5] - 2026-11-12

### Fixed

- **`Release Coverage` can see merge commits.** Its reports-only exemption
  listed changed files with `git diff-tree --no-commit-id --name-only -r HEAD`,
  which returns nothing for a merge without `-m`, so a merge that brought only
  `docs/qa/fleet-sweeps/*` and `docs/qa/spec-sweeps/*` never reached the
  exemption and fell through to `::error::HEAD is not release <tag>`. The
  exemption now diffs against `HEAD^1` (where `main` was), which is the right
  question on a merge and identical on an ordinary commit. The same defect
  fired on AIGGP `af0f102` on 2026-11-12 and is fixed there in `v1.3.18`;
  this template's copy carried the identical command.

## [3.8.4] - 2026-11-12

### Added

- **`PREVENT-SUB-001` blocks tooling submodules from being committed into a
  consumer repo.** A change to `.gitmodules` that names
  `agent-guardrails-template` (or `DevGate-Agentic-Framework`) is a `critical`
  pattern violation. The tooling checkout is local-only: run the gates from it
  on disk and push only the consumer's own code fixes.

### Changed

- **The embedding guide describes the contract the rule enforces, not the one
  it forbids.**
  `docs/getting-started/submodule-and-consumer-wiring.md` instructed consumers
  to `git submodule add … .agent-guardrails` and commit the registration —
  exactly what `PREVENT-SUB-001` now rejects — and v3.8.3 shipped that as the
  embed mode's contract. The guide now records the embed mode as **blocked by
  the new rule**, keeps the copy-in mode as the supported path, and describes
  the local, untracked checkout as the way to keep the framework's gates
  available without committing them. `README.md`'s version section points at
  the new release notes.

## [3.8.3] - 2026-11-09

### Added

- Docs: **submodule embedding & consumer wiring guide**
  (`docs/getting-started/submodule-and-consumer-wiring.md`). It states the two
  consumption modes (copy-in advisory files vs. a vendored submodule checkout),
  gives the embed procedure, the scope lesson, coexistence with a second
  framework gate submodule (DevGate), living with the pin, and how to verify
  the wiring. `README.md`, `docs/getting-started/how-to-apply.md`,
  `index-map.md` and `toc.md` link to it.

### Fixed

- CI: `regression-guard.yml` grants `issues: write` and `pull-requests: write`
  for its PR-comment step. Without an explicit `permissions:` block the job
  token is read-only outside main pushes, so every `pull_request` run ended
  with `Resource not accessible by integration` (403) even when every
  regression gate inside the job passed. Main pushes were unaffected because
  the comment steps are `pull_request`-gated.

- `CHANGELOG.md` no longer carries a second, misplaced `## [3.8.2]` section
  below the 3.6.0 notes (a stray copy left by the re-tag commit `d8e4ecd`,
  which added the heading twice) and no longer repeats its own history from
  `3.8.2` onward. The file now reads in a single order: version headings
  newest-first; a release heading names one section only.

## [3.8.2] - 2026-11-06

### Changed
- OpenSpec: archived the four routed aiggp-03/04/05/06 packages (5/5 tasks
  each). Their deltas are published as six specs (`categories-and-actions`,
  `evidence-and-conformance`, `isolation-levels`, `conformance-and-evidence`,
  `policy-and-conformance`, `provenance-records`), 15 total, each with a
  written Purpose and a `Status: CLOSED` line. INDEX.md no longer lists change
  packages; strict validation 15 passed, 0 failed.
- Gates: `pi-extension/` and `mcp-server/` scoped out of `guardrails-scan.mjs`
  via `.guardrails/scope.json` so the publish pipeline can run. 50 findings in
  `pi-extension/`; two overlay-rule false positives in `mcp-server/`.

## [3.8.1] - 2026-11-05

### Fixed

- **The release workflows could not schedule.** `Release Published` and
  `Release Coverage` declared `runs-on: devgate`, a label no runner in this
  repository carries. Both runs queued indefinitely while the other six
  workflows in the same push completed, so v3.8.0 never received its GitHub
  Release. Both jobs now run on `ubuntu-latest`. Spec 19 R19-13 reserves the
  self-hosted `guardrails-ci-host-a` label for `team-validation-fleet.yml`, which
  must carry no write scope, while publishing needs `contents: write`.

### Added

- GitHub Release for **v3.8.0**, published from its existing annotated tag to
  close the gap the unschedulable publisher left behind.

## [3.8.0] - 2026-11-05

### Added

- **Cross-product evidence verification** through the authenticated
  `POST /api/evidence/verify` route, including trust-store, signed-evidence, and
  revocation-snapshot checks. Evidence remains bounded authorization context,
  never an OpenAgentPlatform effect grant.
- **Sandbox secret and state-persistence handling**: declared secret names are
  scrubbed from L0/L1 execution environments, selected environment variables
  can be forwarded to rootless L2, and the checked-in capability manifest now
  covers the implemented state-persistence cells.
- Guardrail implementations for injection detection, streaming content
  filtering, L0–L2 sandboxing, multi-agent conflict resolution, provenance
  chains and caches, and an observe-only OAP checker library.
- **Release Published** and **Release Coverage** workflows: annotated-tag
  publishing validates the tagged commit, `VERSION`, and dated changelog notes;
  `main` must be covered by its declared release.
- Site material and shared agent-guidance skills for the current repository.

### Changed

- The web exposure boundary narrows unauthenticated metrics, documentation, and
  OpenAPI access under the production/public deployment modes.
- README status tables now distinguish wired behavior, optional configuration,
  library-only helpers, and proposed controls rather than conflating them.
- Root and MCP-server version references now follow the released `VERSION`.

### Known boundaries

- Injection L4 LLM self-check is not implemented; enabling it fails closed.
- Redis-backed provenance caching and system-prompt provenance augmentation are
  implemented helpers without production selection or call-site wiring. The
  engine uses the in-memory provenance cache.
- The OAP checker is a tested library, not a registered MCP tool or REST route.
- Spec 12's exposure boundary remains proposed beyond the implemented narrowing;
  this release does not claim every proposed control is enforced.

### Release history

- This is the first v3.x release made from current `main`. The old v3.7.1 tag is
  on a separate development line and is not this release's diff base. See
  [detailed v3.8.0 notes](docs/releases/v3.8.0.md).

---

## [3.7.1] - 2026-08-23

### Changed

- Refreshed the README to cover the v3.7 guardrail subsystems (prompt injection
  defense, content filtering, sandboxing, multi-agent safety, provenance, and
  compliance mapping) and corrected the registered tool count to 37.

---

## [3.7.0] - 2026-08-23

### Added

- **Six 2026 guardrail-gap subsystems** as a new `internal/guardrails` Go package,
  each backed by a design spec under `docs/specs/guardrail-gaps-2026/`:
  - **Prompt injection defense** (Spec 01) — 4-layer pipeline (pattern → perplexity →
    classifier → LLM self-check) with source-based trust policies.
  - **Semantic content filtering** (Spec 02) — S1–S15 safety taxonomy (Llama Guard +
    two coding-specific categories S14/S15), multi-backend (LlamaGuard via Ollama,
    OpenAI Moderation), policy engine with per-category/rule thresholds and overrides,
    result cache, fail-open/fail-closed.
  - **Runtime sandbox isolation** (Spec 03) — L0/L1/L2 levels (direct / unshare
    namespaces / podman-docker rootless) with resource limits and network isolation.
  - **Multi-agent safety policies** (Spec 04) — safety-chain with
    `scan_and_block`/`scan_and_warn`, constraint resolution, and FourLaws validators.
  - **Indirect prompt injection / provenance** (Spec 05) — source-trust tracking,
    ROT13/obfuscation decoding, provenance cache.
  - **Regulatory compliance mapping** (Spec 06) — maps guardrail features to
    frameworks (GDPR, SOC 2, ISO 27001, EU AI Act, etc.).
- **`guardrail_classify_content` MCP tool** — classifies text against the S1–S15
  taxonomy; returns per-category scores and actions.
- **`guardrail_check_policy` MCP tool** — checks text against a named content policy;
  returns violations.
- **`SetGuardrailsEngine` setter** on `MCPServer` and `Engine.CheckPolicy` convenience
  method; engine constructed in `cmd/server` when `OLLAMA_URL` is set (Llama Guard
  backend) with `OLLAMA_MODEL` overriding the default `llama-guard-3`.
- **AllowedHosts egress filtering at sandbox L2** — when `AllowedHosts` is set
  (and `NetworkMode` is empty), L2 sandboxes route outbound traffic through a
  local CONNECT forward proxy on a `guardrail-egress` bridge network with
  `HTTP_PROXY`/`HTTPS_PROXY` injected; any setup failure falls back to
  `--network=none` (fail-closed). Empty `AllowedHosts` keeps `--network=none`.

### Changed

- Resolved 12 QA review findings across the new subsystems (data races, taxonomy
  mismatch, fail-closed error paths, cache pointer sharing, inert engine defaults,
  sandbox violation detection, registry no-ops, dead config, provenance dedup, etc.).
- Enforced the 500-line file limit across new `.go` files.
- Enforced the 500-line file limit across pre-existing handler files, splitting
  `internal/web/handlers.go`, `internal/team/manager.go`, the metrics package,
  the MCP tool/handler and team-tool files (and their tests), and the
  `validation`/`ingest`/`updates` internals into focused files under 500 lines.
- **Second full QA review pass** (5 subsystem reviewers) resolved 36 further findings:
  - **Sandbox (2× P0)**: security denials at L2/L1 no longer cascade down to
    host execution — fallback is restricted to genuine setup errors and fails
    closed; `SandboxViolations` / `ErrSandboxViolation` are now actually
    populated and returned (previously a no-op behind passing tests).
  - **Sandbox network**: `AllowedHosts` no longer silently uses `--network=host`;
    default is `--network=none` (fail-closed) with a `NetworkMode` escape hatch.
  - **Policy engine**: unknown `policy_id` fails closed (was `Compliant: true`).
  - **Engine.Evaluate**: Trusted-source tagging no longer bypasses the content
    filter — trusted sources skip only the injection deep-scan.
  - **Injection pipeline**: classifier-flagged input with low confidence reports
    `Safe: false`; unparseable Ollama output fails closed; `regexp2` patterns get
    a 2s match timeout; multi-agent validator errors fail closed; FourLaws scope
    check runs without context; destructive-command patterns resist flag-order and
    path obfuscation.
  - **Content filter**: bounded result cache with max-size eviction, stoppable
    prune loop, cache invalidation on rule/backend changes, correct
    violence/graphic and sexual/minors score mapping.
  - **Provenance**: glob `*` respects segment boundaries, cache keys include
    source/agent, `**` matches root files and requires a real middle segment,
    base64 decoding needs an explicit marker, ROT13 detection strengthened,
    case-insensitive pattern matching.
  - **Registry/MCP**: `EvaluateInput` honors explicit categories (no bash
    fallback), `guardrail_check_policy` / `guardrail_classify_content` docs match
    their registered schemas.
- Removed unreferenced `internal/adapters` package (broken build since v3.2.0).
- Fixed 5 pre-existing team-tool test failures (phase validation used the wrong
  validator, ran after project load, and read fixtures from the repo root instead
  of the package `.teams/` dir); test cleanup now removes repo-root artifacts.
- `.gitignore`: removed a rule that silently ignored new
  `mcp-server/internal/mcp/*_test.go` files; ignored transient team-manager
  backups and lock-file artifacts.

### Fixed

- ROT13 false positives in obfuscation decoding (English letter-frequency heuristic).
- Glob matching for `**` now requires a path separator.
- OpenAI Moderation backend category mapping aligned with the canonical taxonomy.

---

## [3.5.0] - 2026-08-18

### Release: Interactive Bash Permission Prompts for the pi Extension

**Type:** Minor Version Bump (new feature — pi extension bash permission UX)
**Requires:** Config change optional — defaults enable interactive prompts; set `allowDanger.enabled: false` to restore the legacy hard-block behavior.

The pi extension's bash handling moves from a hard-block dead-end to a full interactive
permission system. Dangerous commands now prompt for approval with four scopes (once /
session / always / deny); catastrophic-tier commands require type-back confirmation but
remain grantable. A new `guardrail_allow_danger` tool manages a persisted allow-list at
runtime. See [docs/releases/v3.5.0.md](docs/releases/v3.5.0.md) for full notes.

#### Added
- **`createBashPermissionHandler`** — unified bash decision path: normalize → legacy
  fallback → persisted allow-list → session allowance → classify → safe-level resolution
  / dangerous prompt / catastrophic type-back. Replaces `createBashSafetyHandler`.
- **Interactive scope prompts** via `ctx.ui.select`: Allow once / Allow for session /
  Always allow / Deny. Dismissed dialog (`undefined`) denies. No UI denies with audited
  reason (preserves non-interactive / RPC behavior).
- **Catastrophic-tier type-back** — fork bombs, `mkfs` (as a command token), `rm` with
  flags targeting bare `/`, `dd` writing to a device node. Still grantable; type-back is
  a UX safeguard, not a hard block. Toggled by `allowDanger.requireTypebackForCatastrophic`.
- **`guardrail_allow_danger` tool** — runtime allow-list management: `add` (exact or
  regex pattern, with `sessionOnly` option), `remove`, `list`, `clear`. All mutations
  audited; `clear` at critical severity.
- **`DangerAllowList`** (`permissions/danger-allow-list.ts`) — persisted allow-list with
  exact and pattern entries; corrupt-file tolerant, invalid-regex skip at load.
  `normalizeCommand` helper (trim + collapse whitespace) exported for reuse.
- **`PermissionManager` session allowances** — `allowSessionDanger` /
  `isSessionDangerAllowed` (in-memory, normalized, non-persisted).
- **`HaltChecker.isCatastrophic(cmd)`** — catastrophic classification helper.
- **`allowDanger` config section** — `{ enabled: true, requireTypebackForCatastrophic: true }`
  with partial-config merge (spread, not `??`).
- **`getAllowListPath()`** in config.ts — `~/.pi/agent/extensions/pi-guardrails/allowlist.json`.
- **`ApprovalScope`, `AllowListEntry`, `AllowDangerConfig`, `AllowDangerParams`** types.
- Release notes at [docs/releases/v3.5.0.md](docs/releases/v3.5.0.md).

#### Changed
- **`Violation.severity`** widened from `"warning" | "critical"` to
  `"info" | "warning" | "critical"` — allows at `info`, denies at `warning`. Existing
  `ViolationLog` summary counts only branch on critical/warning, so behavior unchanged.
- **`CommandCheckResult.category`** now required and always populated (`"safe"` on
  non-halting commands) so the prompt can name the risk tier.
- **`createPermissionHandler`** now early-returns for `bash` (owned by
  `createBashPermissionHandler`). Non-bash tool behavior unchanged.
- **Handler registration order** in `index.ts`: `createPermissionHandler` →
  `createBashPermissionHandler` → `createPreEditHandler` →
  `createInjectionDefenseHandler`. Inline comments document the invariant.
- **pi-extension README** — Tools table (`guardrail_allow_danger` row), Bash permission
  prompts bullet, Tool Permissions section (ask-level distinction), Bash permission
  prompts subsection, Danger allow-list subsection, config example (`allowDanger`),
  storage entry (`allowlist.json`).
- **Catastrophic patterns tightened** — `mkfs` requires command-token boundary (no
  false positives on `cat mkfs.txt`); `rm` allows intervening flags (catches
  `--no-preserve-root`).

#### Removed
- **`createBashSafetyHandler`** — replaced by `createBashPermissionHandler`.
- **`PermissionManager.pendingConfirmations` / `confirmToolCall`** — dead code (nothing
  populated or read them).

#### Migration
- **Default behavior changes**: bash commands that were hard-blocked now prompt. To
  restore the old behavior, set `allowDanger.enabled: false` in config.json, or set
  `tools.bash: "blocked"` in `toolPermissions` to block all bash.
- **Non-interactive / RPC users**: no action needed. When no UI is available, bash that
  would prompt is denied with an audited reason.
- **Config**: the `allowDanger` section is optional. Defaults apply if absent.

---

## [3.4.0] - 2026-08-15

### Release: Documentation Redo, pi-extension Restoration, and Content Split

**Type:** Minor Version Bump (documentation restructure + extension restoration)
**Requires:** No changes — MCP server, tools, and API identical to v3.3.0

This release reorganizes the entire documentation set, restores the pi-extension
to main, and splits game/vision content into private companion repos. Old doc
links break; see [docs/releases/v3.4.0.md](docs/releases/v3.4.0.md) for a migration note.

#### Added
- **pi-extension** restored to main — the `@thearchitectit/pi-guardrails` TypeScript
  extension (63 files) for the pi coding agent, with MCP bridge, injection detector,
  sandbox, and 10 skills.
- **Private companion repos** — `agent-guardrails-game-design` (new) holds game
  design docs and 3D development guardrails; `radredeye` holds vision pipeline docs.
- **Per-directory `INDEX.md`** files (24) for lean navigation.
- Release notes at [docs/releases/v3.4.0.md](docs/releases/v3.4.0.md).

#### Changed
- **Documentation restructure** — new taxonomy (`getting-started/`, `architecture/`,
  `integrations/`, `teams/`, `mcp-server/`, `rules/`, `archive/`); all files renamed
  to `lowercase-kebab-case.md`.
- **Navigation rebuilt** — `index-map.md` rewritten as a lean keyword→file map;
  `toc.md` trimmed to a flat listing. Markdown files: 185 → 242 (more files, each
  focused and under the 500-line limit).
- **`HEADER_MAP.md` dropped** (1033 lines of line-number refs that broke on every
  edit) — replaced by `index-map.md` + per-directory `INDEX.md`.
- **README** updated — version badge v3.4.0, links point at new doc paths and the
  private companion repos, HEADER_MAP references removed.

#### Merged (duplicate clusters → single docs)
- OpenCode integration: `OPENCODE_INTEGRATION.md` + `OPCODE_INTEGRATION.md` (typo) → `integrations/opencode.md`
- Python migration: `PYTHON_TO_GO_MIGRATION.md` + `PYTHON_MIGRATION.md` → `mcp-server/python-to-go-migration.md`
- Contributing: `docs/CONTRIBUTING.md` folded into root `CONTRIBUTING.md`
- Rules meta: `RULES_FROM_MD.md` + `RULE_PATTERNS_GUIDE.md` → `rules/writing-rules.md` + `rules/extracting-rules.md`

#### Archived (stale point-in-time docs → `docs/archive/`)
- 21 docs: MCP server plan (2093 lines), Project Sentinel plan, April audit report,
  June 2026 platform review + implementation report, team-tools gap analysis +
  remediation plan, all sprint records (001–006 + v1.0–v1.4), Clean CQRS architecture map.

#### Removed
- **Dead game-build code** — `game_build.go`, `game_validator.go`, `game_validator_test.go`
  (compiled but never registered as MCP tools, no callers).
- **Game content** — 5× `3d-game-dev` skill copies + `GAME_BUILD_VALIDATION.md` (moved
  to private `agent-guardrails-game-design` repo).
- **Vision docs** — `vision-pipeline.md` + `vision.example.yaml` (moved to `radredeye`).
- **`.openclaw/`** orphan directory (held only the game skill, referenced by nothing).
- Byte-identical duplicate `mcp-server/.guardrails/pre-work-check.md`.
- `RULES_INDEX_MAP.md` (folded into `INDEX_MAP.md`).

#### Fixed
- Stale facts across docs reconciled to the live server: port 8094 → 8080/8081,
  SSE → stateless StreamableHTTP, Python `mcp_server.py` references removed,
  Go 1.23 → 1.25+, version matrix updated to v3.3.x.
- Zero broken internal links across all live markdown (verified).

#### Stats
- 16 commits, 282 files changed, +19,859 / −17,371.
- 4 duplicate clusters merged, 21 docs archived, 16 oversized files split.
- MCP tools: 35 (unchanged). MCP resources: 11 (unchanged).

---

## [3.3.0] - 2026-08-15

### Release: Stateless StreamableHTTP Transport, Repo Cleanup, and Deployment Fixes

**Type:** Minor Version Bump (transport migration + infrastructure fixes)
**Requires:** Go 1.25+

This release moves the MCP server from the legacy SSE transport to stateless
StreamableHTTP, fixes the build so the server actually compiles and runs on a
fresh install, and pays down a large pile of accumulated repo debt. If you have
an SSE-based client config, you need to update it — see **Migration Notes** below.

#### Changed

- **MCP Transport** — Migrated from SSE to stateless StreamableHTTP
  - Replaced `server.NewSSEServer` with `server.NewStreamableHTTPServer` (mcp-go v0.58.0)
  - Stateless mode: no session IDs, no persistent connections — each `POST /mcp` is independent
  - Single `POST /mcp` endpoint replaces the two-step SSE flow (`GET /sse` + `POST /message?session_id=...`)
  - `Shutdown()` now actually shuts down the MCP transport (was a no-op)
  - Removed dead `/mcp/v1/sse` auth-path skip in web middleware
  - Updated all client config examples and docs to the new endpoint
- **Go toolchain** — 1.25+ required; updated `Dockerfile` builder image (was pinned to Go 1.23) and CI workflow (was pinned to Go 1.21, which couldn't build the module at all)
- **Deployment compose files** — container bind address is now configurable
  - `BIND_ADDR` env var controls the host interface ports bind to (defaults to `127.0.0.1`, i.e. localhost only — set it to a specific interface if you need the server reachable from other hosts)
  - Dropped the deprecated `version:` key from compose files
- **Repository hygiene** — removed ~53MB of committed binaries and tarballs, junk/scratch/test-data files, and duplicated navigation docs; moved game-design, 3D-development, and Hermes-2026 docs to a private companion repo; restructured root directory and consolidated changelogs

#### Fixed

- **Build was broken in v3.2.0** — `internal/mcp` was written against an mcp-go API that never shipped; the package did not compile. Ported to mcp-go v0.58.0 with per-tool registration and mechanical type fixes. The server now builds cleanly.
- **Database migrations failed on fresh installs** — repaired and renumbered the migration set (now a clean 001–018 sequence):
  - `failure_registry` and `audit_log` were declared as partitioned tables whose primary key omitted the partition column — invalid in PostgreSQL, so the tables never got created. They are plain tables now.
  - Removed a call to a nonexistent partition-management function, a trailing-comma syntax error, a `VARCHAR`→`UUID` foreign key, and FKs pointing at tables that don't exist in this schema
  - Fixed duplicate migration numbers that broke golang-migrate ordering
- **PostgreSQL and Redis containers crash-looped on first deploy**
  - `no-new-privileges` blocked the postgres:alpine entrypoint's setuid privilege drop; postgres now runs with the minimal capability set it needs
  - redis:7-alpine has no `/usr/local/etc/redis` directory — configuration now passes via CLI flags, running as the image's `redis` user directly
- **JWT secret validation rejected valid random secrets** — the check counted set bits per byte (popcount), which measures bit density of the ASCII encoding rather than randomness; `openssl rand -hex` secrets randomly failed it. Replaced with Shannon entropy over byte frequencies.
- **Stale documentation** — refreshed status/audit docs, fixed dead links after the doc reorganization, archived outdated release notes

#### Migration Notes (v3.2.x → v3.3.0)

1. **Update client configs:** point MCP clients at `POST /mcp` instead of the old SSE URL (`/mcp/v1/sse`). Example:

   ```json
   {
     "mcpServers": {
       "guardrails": { "url": "http://your-host:8080/mcp" }
     }
   }
   ```

2. **No session handling needed:** there are no session IDs to track. Each request is independent.
3. **Go 1.25+** if building from source.
4. **Fresh databases:** migrations apply cleanly from empty; existing databases with partially-applied old migrations should drop and re-apply (no production data lives in the previously-broken tables).
5. **Exposed ports default to localhost.** Set `BIND_ADDR` only if you need the server reachable off-box.

#### Stats

| Metric | Value |
|--------|-------|
| Commits | 26 |
| Files changed | 217 (+3,100 / −15,485 lines) |
| MCP tools | 35 |
| MCP resources | 11 |
| Database migrations | 18 (clean sequence) |
| Repo weight removed | ~53MB of binaries/tarballs |

---

## [3.2.0] - 2026-06-16

### Release: Platform Review Sprint — 7 Features, All P0 Fixes

**Type:** Minor Version Bump (new features + security hardening)
**Branch:** `feature/platform-review-june-2026` (14 commits)
**Review:** [Platform Review](docs/archive/reviews/PLATFORM_REVIEW_2026-06-14.md) | [Implementation Report](docs/archive/reviews/IMPLEMENTATION_REPORT_2026-06-14.md)

#### Added

- **CI/CD Enforcement Pipeline** — `POST /api/v1/policy/check`
  - Checks content against active guardrail policies with line/column precision
  - Category filtering (bash, git, file_edit), audit logged
  - New models: `PolicyCheckRequest`, `PolicyCheckResponse`, `PolicyViolation`

- **Webhook Notification System** — 5 MCP tools + database store
  - HMAC-SHA256 signed payloads with configurable secret per webhook
  - 3-attempt retry with exponential backoff, circuit breaker per URL (sony/gobreaker)
  - Fire-and-forget goroutines (non-blocking EventBus)
  - Events: `violation.detected`, `halt.triggered`, `budget.exceeded`
  - MCP tools: `configure_webhook`, `test_webhook`, `list_webhooks`, `delete_webhook`, `get_webhook_deliveries`

- **Token Budget Ledger & Cost Governor** — 5 MCP tools + vision pipeline instrumentation
  - Pricing table for Claude 3.5 Sonnet, Claude 3 Opus, Claude 3 Haiku, GPT-4o, GPT-4-turbo, GPT-3.5-turbo, local-llama
  - Budget configs with token/cost limits, daily/weekly/monthly periods, alert thresholds
  - Vision pipeline now tracks `InputTokens`/`OutputTokens` from Anthropic, OpenAI, and local LLaMa responses
  - EventBus integration: emits `budget.exceeded` when alert threshold crossed
  - MCP tools: `configure_budget`, `get_budget_status`, `list_budgets`, `get_budget_history`, `delete_budget`

- **Agent Lifecycle State Machine** — 5 MCP tools + audit trail
  - States: `idle` → `planning` → `active` → `review` → `release` (or `halted`)
  - Validated transitions with full audit trail in `agent_state_transitions` table
  - Admin override (`force_agent_state`) with required justification
  - MCP tools: `create_agent_session`, `transition_agent_state`, `get_agent_state`, `list_agent_sessions`, `force_agent_state`

- **OpenAPI 3.1 Specification + Scalar API Explorer**
  - Full spec covering all 31 REST endpoints across 10 tags
  - Schema definitions for all request/response types
  - Scalar API reference UI served at `/docs` (no auth required)
  - Raw spec at `/openapi.yaml`

- **Docker Compose Local Development Stack**
  - PostgreSQL 16 + Redis 7 + MCP server with health checks
  - Environment-driven config from `.env` file
  - Makefile targets: `compose-up`, `compose-down`, `compose-logs`, `compose-ps`, `compose-restart`

- **Database Migrations** — 3 new migrations
  - `014`: `webhook_configs`, `webhook_deliveries` (webhook notifications)
  - `015`: `budget_configs`, `budget_entries` (token budget tracking)
  - `016`: `agent_sessions`, `agent_state_transitions` (agent lifecycle)

- **15 New MCP Tools** (total: 32)
  - 5 webhook tools, 5 budget tools, 5 lifecycle tools

#### Fixed

- **Build broken** — removed unused `log/slog` and `sync` imports in `domain/cqrs.go`
- **Duplicate function** — removed duplicate `buildToolResult` from `mcp/server.go`
- **Dead halt condition** — `len(criticalEvents) < 0` always false, changed to `> 0`
- **SSRF (4 vectors)** — added `safeReadFile()` helper with path traversal validation in `mcp/tools_extended.go`
- **ReDoS** — exported `validation.CompilePattern()`, replaced raw `regexp.Compile` in `web/handlers.go`
- **Unauthenticated endpoints** — `/api/ingest`, `/api/ingest/sync`, `/api/updates/check` now require auth
- **File extension bypass** — removed `.json` from public file extension allowlist in middleware
- **Session token entropy** — increased from 64-bit to 192-bit, added `rand.Read` error check
- **Secrets scanner gaps** — expanded from 7 to 22 patterns (added GCP, Azure, Stripe, npm, PyPI, Hugging Face, DB connection strings, SendGrid, Twilio, Mailgun)

#### Changed

- **README.md** — updated version badge to v3.2.0, capability table expanded with CI/CD enforcement, webhooks, budget ledger, lifecycle management
- **INDEX_MAP.md** — added 10 new entries for all new features and documentation
- **`.env.example`** — added `JWT_SECRET`, `REDIS_PASSWORD`, Docker Compose instructions

#### Stats

| Metric | Value |
|--------|-------|
| Commits | 14 |
| New files | 24 |
| Modified files | 27 |
| Lines added | ~4,227 |
| New MCP tools | 15 (17 → 32) |
| New database tables | 6 |
| Security fixes | 8 |
| Secret patterns | 7 → 22 |

---

## [3.1.0] - 2026-05-12

### Release: Structural Reorganization & README Update

**Type:** Minor Version Bump (documentation organization + bug fixes)

#### Changed

- **README.md** - Comprehensive review and update for v3.1.0
  - Fixed broken 3D_GAME_DEVELOPMENT.md link (now points to `docs/game-design/3d/`)
  - Added missing 3D documents: 3D_MATHEMATICAL_FOUNDATIONS.md, 3D_MODULE_ARCHITECTURE.md, AI_DEBUGGABLE_3D_ARCHITECTURE.md, 3D_GUARDREL_PROPOSALS_V1.2.md
  - Added AI-Powered Development 2026 10-part guide series to "What's Included"
  - Added Hermes 2026: AI in 3D Game Development 9-part dossier series
  - Updated project structure to include `docs/game-design/3d/` subdirectory
  - Updated documentation file count: 44+ → 68+
  - Updated version badge: v3.0.0 → v3.1.0
  - Updated version history with v3.1.0 and v3.0.0 entries

- **Consolidated 3D game development docs** into `docs/game-design/3d/` subfolder
  - All Hermes 2026 dossier parts now live in `docs/game-design/3d/`
  - All 3D-specific guardrail documents grouped under `3d/` for logical discovery

#### Fixed

- **Broken link** in README.md Game Design section (missing `/3d/` path segment)
- **Missing documentation references** for v3.0.0 content in README.md
- **Outdated version history** showing v2.8.0 as current

---

## [3.0.0] - 2026-05-12

### Major Release: 3D Game Development & AI-Powered Development 2026

**Type:** Major Version Bump (new domain + comprehensive guide)

#### Added

- **docs/game-design/3d/3D_GAME_DEVELOPMENT.md** (416 lines) - Comprehensive 3D game development guardrails v1.0
  - AI-assisted 3D workflow guardrails, engine-agnostic patterns (Godot, Unity, Unreal)
  - Asset pipeline safety, shader generation constraints, physics deterministic rules
  - Performance budgets for 3D: draw calls, poly counts, texture memory
  - XR/VR 3D specific: comfort zones, locomotion safety, spatial audio

- **AI-Powered Development 2026: 10-Part Guide Series** (~3,023 lines total) - From Intro to Master
  - Split into modular 500-line-compliant parts for agent-friendly navigation
  - Part 1: Introduction & Foundations (Ch 1–2) | Part 2: Prompt Engineering | Part 3: Context & Iteration
  - Part 4: Quality & Architecture | Part 5: Legacy & Agents | Part 6: Building Agents & Tool Use
  - Part 7: Multi-Agent Systems | Part 8: Security, Ethics & Future | Part 9: Appendices A–C | Part 10: Appendix D (MoA)
  - Covers agent ecosystems, neural engines, vibe coding, MoA, swarm intelligence, responsible AI

- **AI in 3D Game Development 2026: 9-Part Dossier Series** (~1,015 lines total) - The 2026 Dossier
  - Split into modular 500-line-compliant parts for agent-friendly navigation
  - Part 1: Introduction & Executive Summary | Part 2: Asset Generation & Engine Integration
  - Part 3: World Generation & Neural Rendering | Part 4: NPCs, Dialogue & Animation
  - Part 5: Code Generation & Neural Physics | Part 6: QA, Testing & Business Landscape
  - Part 7: Legal, Ethics & Case Studies | Part 8: Technology Deep-Dives & Future Outlook | Part 9: Appendices
  - Live research synthesis: Ollama Search API + parallel agent analysis + domain expertise

- **docs/game-design/3d/3D_MATHEMATICAL_FOUNDATIONS.md** (290 lines) - 3D Mathematical Foundations for Game Development
  - Linear algebra, trigonometry, spatial geometry reference for AI agents
  - Matrix operations, quaternion math, vector geometry, collision math
  - Pre-validated formulas agents can apply without derivation

- **docs/game-design/3d/3D_MODULE_ARCHITECTURE.md** (237 lines) - 3D Game Design Module Architecture
  - Blueprint bridging LLM capabilities with deterministic 3D rendering/physics
  - Module boundaries, data flow, state management for 3D engines
  - Agent-safe architecture patterns for autonomous 3D code generation

- **docs/game-design/3d/AI_DEBUGGABLE_3D_ARCHITECTURE.md** (302 lines) - AI-Debuggable 3D Game Architecture
  - Patterns enabling AI agents to troubleshoot 3D game features autonomously
  - Constraint-aware design: AI is blind to visual feedback, limited by context window
  - Debug instrumentation, assertion patterns, self-validating 3D systems

- **docs/game-design/3d/3D_GUARDREL_PROPOSALS_V1.2.md** (201 lines) - v1.2 Proposed Additions
  - Draft proposals from Hermes 2026 AI Dossier review by parallel subagents
  - Experimental guardrails for neural radiance fields, procedural geometry, AI NPCs

#### Changed

- **README.md** - Version badge updated to v3.0.0, added 3D game development references
- **INDEX_MAP.md** - Added 19 new entries for split AI 2026 and Hermes dossier parts, updated counts (86 → 103 docs)
- **HEADER_MAP.md** - Added section-level mappings for all 19 split document parts; removed monolithic entries
- **TOC.md** - Added split document parts, updated file totals (51 → 68 docs, 103 → 120 total files)

---

## [2.8.0] - 2026-03-14

### Major Release: AI-First Reframe & Gap Remediation

**Type:** Major Version Bump (new documents + framework reframing)

#### Philosophy Change

- **Reframed entire framework** as AI-first rapid development enablement
- Core message: "Guardrails are your license to move fast"
- Vibe coding philosophy introduced across all documents
- Constraints repositioned as speed enablers, not restrictions

#### Added

- **docs/ai-dev/AI_ASSISTED_DEV.md** - Centerpiece: AI development patterns, decision matrix, vibe coding workflow
- **docs/state/STATE_MANAGEMENT.md** - State architecture decision tree, client/server/offline/CRDT patterns
- **docs/generative/GENERATIVE_ASSET_SAFETY.md** - AI content disclosure, C2PA metadata, procedural generation safety
- **docs/monetization/MONETIZATION_GUARDRAILS.md** - IAP ethics, loot box transparency, virtual economy balance
- **docs/multiplayer/MULTIPLAYER_SAFETY.md** - Social safety, chat moderation, matchmaking fairness, CSAM detection
- **docs/analytics/ANALYTICS_ETHICS.md** - Consent tiers, data minimization, A/B testing ethics
- **docs/deployment/CROSS_PLATFORM_DEPLOYMENT.md** - App store compliance matrix, CI/CD, feature flags, progressive rollout
- **skills/shared-prompts/vibe-coding.md** - Canonical vibe coding principles (5 principles)
- **examples/flutter/cross-platform/** - Flutter guardrails: config, ethical widgets, accessibility wrappers
- **examples/gdscript/godot-game/** - Godot GDScript: comfort zones, ethical UI, accessibility manager

#### Changed

- **README.md** - Repositioned as AI-first rapid development framework, added "The Paradox" section, vibe coding context
- **CLAUDE.md** - Added Vibe Coding Philosophy, speed-first Token-Saving Rules framing
- **QUICK_SETUP.md** - Added "What You Can Now Do" section, velocity-first subtitle
- **docs/AGENT_GUARDRAILS.md** - Reframed Four Laws as speed enablers, added "How These Laws Enable Rapid Development"
- **PROMPTING_GUIDE.md** - Added "Rapid Development Patterns (Vibe Coding)" section with 4 prompt patterns
- **docs/game-design/2026_GAME_DESIGN.md** - Reframed as AI enablement, added "AI-Optimized Development"
- **docs/ui-ux/2026_UI_UX_STANDARD.md** - Added "AI Generation Optimization" section
- **docs/accessibility/ACCESSIBILITY_GUIDE.md** - Reframed for AI-generated components, Agent-GDUI-2026 enforcement
- **docs/spatial/SPATIAL_COMPUTING_UI.md** - Added "AI-Driven Spatial Development" section
- **docs/ethical/ETHICAL_ENGAGEMENT.md** - Added "Automated Ethical Review" section
- **INDEX_MAP.md** - Added 10 new entries for new docs and examples
- **HEADER_MAP.md** - Added section-level mappings for all 7 new docs
- **TOC.md** - Added new document categories and updated totals

---

## [2.7.0] - 2026-03-14

### Major Release: 2026 UI/UX & Game Design Update

**Type:** Major Version Bump (breaking changes in documentation structure)

#### Added

- **Agent-GDUI-2026** role - Specialized agent for game design, spatial computing, UI/UX
- **docs/game-design/2026_GAME_DESIGN.md** - Game design guardrails, XR/VR comfort zones, platform performance budgets
- **docs/ui-ux/2026_UI_UX_STANDARD.md** - UI/UX component patterns, design tokens, animation, responsive breakpoints
- **docs/accessibility/ACCESSIBILITY_GUIDE.md** - WCAG 3.0+ conformance (Bronze/Silver/Gold), perceptual/cognitive/physical accessibility
- **docs/spatial/SPATIAL_COMPUTING_UI.md** - XR/VR/AR/MR layout patterns, comfort zones, latency requirements, depth layering
- **docs/ethical/ETHICAL_ENGAGEMENT.md** - Dark pattern taxonomy and prevention, ethical design principles
- **Four Laws of Spatial Safety** - Comfort First, Accessibility Required, Performance Bound, Ethical Engagement
- **Scala examples** (`examples/scala/functional-ui/`) - Functional composition, type-safe CSS, DDA telemetry
- **R examples** (`examples/r/game-analytics/`) - ggplot2 4.0+, Shiny 2.0+, ethics auditing, retention analysis

#### Changed

- **CLAUDE.md** - Added Agent-GDUI-2026 initialization context and quick links
- **INDEX_MAP.md** - Added 2026 document entries, categories, and cross-references
- **HEADER_MAP.md** - Added section-level mappings for all 2026 documents

## [2.9.0] - 2026-05-08

### Major Release: Core Skill Systems for All Coding Platforms

**Type:** Minor Version Bump (new skills, MCP tool, install workflow)

#### Added

- **Pre-committed Skill Configs** — Skill files for Claude Code, Cursor, OpenCode, Windsurf, and GitHub Copilot now live in the repo root (`.claude/`, `.cursor/`, `.opencode/`, `.windsurfrules`, `.github/copilot-instructions.md`). No more generation at install time.

- **Shared Skill Prompts** (`skills/shared-prompts/`) — 4 new canonical prompt files:
  - `error-recovery.md` — Recovery protocol for failures without making things worse
  - `three-strikes.md` — Track failure attempts, halt at 3 strikes
  - `production-first.md` — Production code before test/infrastructure
  - `scope-validation.md` — File scope authorization and scope creep detection

- **Claude Code Skills** (`.claude/skills/`) — 7 JSON skills:
  - `guardrails-enforcer.json`, `commit-validator.json`, `env-separator.json`
  - `scope-validator.json`, `production-first.json`, `three-strikes.json`, `error-recovery.json`

- **Claude Code Hooks** (`.claude/hooks/`) — 3 shell hooks:
  - `pre-commit.sh` — AI attribution, no secrets, .env check
  - `pre-execution.sh` — Guardrails preamble on operation start
  - `post-execution.sh` — Post-modification secret/error validation

- **Cursor Rules** (`.cursor/rules/`) — 3 markdown rules:
  - `guardrails-enforcer.md`, `production-first.md`, `three-strikes.md`

- **Windsurf Rules** (`.windsurfrules`) — Full guardrails preamble for Windsurf

- **OpenCode Config** (`.opencode/`) — oh-my-opencode.jsonc + skills + 2 agents (`guardrails-auditor`, `doc-indexer`)

- **GitHub Copilot Instructions** (`.github/copilot-instructions.md`) — Repo-level Copilot guidance

- **`guardrail_install_skills` MCP Tool** — Headless setup via MCP with support for:
  - Full platform install (`platforms` arg)
  - Per-skill install (`skill` arg, `action=install`)
  - Single-file clone from GitHub (`path` arg, `action=clone`)
  - List skills/platforms (`list_skills`, `list_platforms`)

#### Changed

- **`scripts/setup_agents.py`** — Refactored from "generate" to "install":
  - `--clone PATH` — Download single file from GitHub raw (branch-aware fallback)
  - `--install-skill NAME` — Install one skill by name (23 skills registered)
  - `--list-skills` — List all available skills with repo paths
  - `--list-platforms` — List all available platforms
  - `--dry-run` — Preview before installing
  - `--mode copy|symlink` — Copy files or symlink to repo source
  - Removed `--claude`, `--opencode`, `--minimal`, `--full` flags

- **`docs/AGENTS_AND_SKILLS_SETUP.md`** — Rewritten for new pre-committed install workflow

- **`docs/INDEX_MAP.md`** — Added AI TOOL INTEGRATION and SHARED SKILL PROMPTS sections

- **`docs/HEADER_MAP.md`** — Added AGENTS_AND_SKILLS_SETUP.md and SHARED SKILL PROMPTS sections

#### Merged from Main

- PR #3: SSE timeout resilience fix
- Sprint 005: Pre-Commit Safety Suite
- Sprint 006: Custom Advisor Roles System
- v2.0.0 / v2.7.0 / v2.8.0 releases
- IDE extensions (VS Code, JetBrains, Neovim, Vim)
- Team management tools (Python → Go migration)

---

## [2.6.0] - 2026-02-15

### Migrated

- **Python to Go Migration Complete** - All team management functionality migrated from Python to Go
  - `scripts/team_manager.py` → `mcp-server/internal/team/` package
  - `scripts/encryption.py` → `mcp-server/internal/team/encryption.go`
  - `scripts/batch_operations.py` → Integrated into Go team package
  - Container now uses `distroless/static` (no Python runtime needed)
  - **Benefits:** 4x smaller container, 10x faster startup, no Python dependencies

### Added

- **Go Team Package** (`mcp-server/internal/team/`)
  - `manager.go` - Core team management (init, assign, unassign, status)
  - `encryption.go` - Fernet encryption at rest (ported from Python)
  - `validation.go` - Input validation (project names, roles, persons)
  - `rules.go` - Team layout rules and phase gates
  - `metrics.go` - Team operation metrics collection
  - `types.go` - Team data structures and interfaces
  - `migrations.go` - Data migration utilities

- **Migration Documentation**
  - `docs/PYTHON_TO_GO_MIGRATION.md` - Complete migration guide for developers
  - API compatibility matrix (Python → Go function mapping)
  - Container deployment changes
  - Troubleshooting guide

### Changed

- **Container Image** - Now uses `gcr.io/distroless/static:nonroot`
  - Removed Python runtime requirement
  - No `scripts/` volume needed
  - Smaller attack surface

- **Environment Variables**
  - Removed: `PYTHONPATH`, `TEAM_MANAGER_SCRIPT`
  - Kept: `TEAM_ENCRYPTION_KEY` (still used by Go implementation)

### Deprecated

- **Python Scripts** - `scripts/team_manager.py` and related Python files
  - Deprecated as of v2.6.0
  - Will be removed in v3.0.0
  - Use Go `team` package instead

### Compatibility

- **MCP Tool API** - Fully backward compatible
  - All tool names unchanged
  - All parameters unchanged
  - All responses identical format

- **Data Format** - No migration needed
  - `.teams/*.json` files remain compatible
  - Existing projects work without changes

---

## [1.12.0] - 2026-02-12

### Added

- **OpenCode MCP Remote Configuration** - Complete setup documentation for remote MCP server connections
  - Added port mapping clarification (internal vs external ports)
  - Documented OpenCode `.opencode/oh-my-opencode.jsonc` MCP server configuration
  - Added troubleshooting section for port confusion and authentication errors
  - Provided working example with correct `Authorization: Bearer` header format

- **Comprehensive README Documentation** - Added complete "How to Use This Platform" section
  - Quick start guides for AI Agent Developers, DevOps teams, and Development Teams
  - Detailed MCP tools documentation with practical examples
  - Common use cases with real-world scenarios (preventing production accidents, code review, test/prod separation)
  - Web UI walkthrough covering Dashboard, Documents, Rules, and Failure Registry
  - Integration examples for GitHub Actions, VS Code, and custom Python client
  - Enhanced troubleshooting section with MCP-specific issues

### Changed

- **README.md MCP Section** - Enhanced clarity for Docker/Podman deployment
  - Added explicit port mapping table showing internal (8080/8081) vs external (8094/8095) ports
  - Clarified which ports to use in different contexts
  - Updated troubleshooting to include port confusion guidance

- **OPENCODE_INTEGRATION.md** - Added comprehensive MCP server configuration section
  - Documented `mcpServers` JSONC configuration format
  - Clarified `type: "remote"` vs local MCP servers
  - Added verification commands for testing MCP connectivity

---

## [1.10.0] - 2026-02-08

### Added

- **MCP Gap Implementation** - 5 new MCP tools for agent safety
  - `guardrail_validate_scope` - Check if file path is within authorized scope
  - `guardrail_validate_commit` - Validate conventional commit format
  - `guardrail_prevent_regression` - Check failure registry for pattern matches
  - `guardrail_check_test_prod_separation` - Verify test/production isolation
  - `guardrail_validate_push` - Validate git push safety conditions

- **MCP Documentation Resources** - 6 new MCP resources for documentation access
  - `guardrail://docs/agent-guardrails` - Core safety protocols
  - `guardrail://docs/four-laws` - Four Laws of Agent Safety
  - `guardrail://docs/halt-conditions` - When to stop and ask
  - `guardrail://docs/workflows` - Workflow documentation index
  - `guardrail://docs/standards` - Standards documentation index
  - `guardrail://docs/pre-work-checklist` - Pre-work regression checklist

- **Web UI Management Interface** - Complete SPA for guardrail management
  - Dashboard with system stats and health status
  - Documents browser (CRUD + full-text search)
  - Rules management (CRUD + toggle switches)
  - Projects management with context editing
  - Failure registry viewer with status updates
  - IDE Tools validation interface
  - 26 API endpoints implemented in JavaScript client

- **Documentation Parity** - Organized 73 markdown files
  - Consolidated "Four Laws" to canonical source
  - Extracted 10 actionable prevention rules to JSON
  - Created document ingestion script for full-text search
  - Added MCP resource handlers for all critical docs

### Changed

- **INDEX_MAP.md** - Updated with new sprint documents and canonical sources
- **docs/AGENT_GUARDRAILS.md** - Now references canonical Four Laws

### Fixed

- **MCP Server Build** - Fixed syntax errors in server.go
  - Removed unsupported Required fields from ToolInputSchema
  - Fixed missing closing brace for ListToolsResult struct

---

## [1.9.6] - 2026-02-08

### Fixed

- **MCP SSE Compatibility** - Restored compatibility with Crush and Go SDK clients
  - SSE keepalive now uses comments (`: ping`) instead of custom event payloads
  - Server now streams JSON-RPC responses as `event: message` over SSE
  - Session-bound queueing prevents response loss on concurrent requests

### Changed

- **Container Build** - Runtime image now includes Web UI static assets (`/app/static`)
- **Web API Access** - Read-only routes for documents/rules/version are publicly browsable

### Documentation

- Updated root README and MCP server README for session_id-based MCP message flow
- Added release notes document: `docs/RELEASE_v1.9.6.md`

## [1.9.5] - 2026-02-08

### Final Production Polish

- **Code Consistency** - Standardized patterns across all packages
- **Edge Case Handling** - Added boundary condition checks
- **Technical Debt** - Cleaned up TODOs and FIXMEs
- **Final Security Review** - Verified all security measures

### Production Readiness

- **Configuration** - Verified all defaults are production-appropriate
- **Graceful Shutdown** - Improved shutdown sequence
- **Health Checks** - Accurate readiness/liveness probes
- **Resource Limits** - CPU/memory quotas configured

### Integration Testing

- **Build Verification** - Clean build with no errors
- **Test Coverage** - Added document model tests
- **Error Scenarios** - Verified error handling paths
- **Shutdown Behavior** - Tested graceful termination

### Documentation

- **API.md** - Updated to match implementation
- **README** - Verified accuracy
- **Deployment Guides** - Reviewed and corrected
- **Release Notes** - Complete for all versions

### Code Quality

- **Formatting** - All files formatted with gofmt
- **Imports** - Optimized and organized
- **Linting** - All lint checks pass
- **Unused Code** - Removed dead code

## [1.9.4] - 2026-02-07

### Performance

- **SSE Optimizations** - strings.Builder, pre-allocated buffers, reduced allocations
- **JSON Encoding** - Buffer pool for JSON marshaling
- **Database Queries** - Optimized document/rule/project queries

### Error Handling

- **Fixed Silent Failures** - GetByID, Count errors now properly handled
- **Error Wrapping** - All errors wrapped with context using %w
- **HTTP Status Codes** - 404 for not found, 500 for server errors
- **Panic Recovery** - Added recovery middleware with metrics

### Configuration

- **Fixed Env Var Naming** - RATE_LIMIT_MCP, RATE_LIMIT_IDE (was MCP_RATE_LIMIT, IDE_RATE_LIMIT)
- **Feature Flags** - Added ENABLE_METRICS, ENABLE_AUDIT_LOGGING, ENABLE_CACHE
- **CORS Config** - Added CORS_ALLOWED_ORIGINS, CORS_MAX_AGE

### Observability

- **Panic Metrics** - Track recovered panics by path
- **Database Metrics** - Connection pool stats, query duration
- **SLO Metrics** - Compliance, error budget burn rate, SLI values
- **Correlation ID** - Request tracing middleware

### API Consistency

- **Route Ordering** - Fixed search routes before parameterized routes
- **Response Formats** - Standardized across all endpoints

## [1.9.3] - 2026-02-07

### Security

- **CORS Origin Validation** - Replaced wildcard CORS with configurable origin validation
- **Secure Session ID Generation** - Uses crypto/rand instead of timestamp-based IDs
- **Security Headers** - Added X-Content-Type-Options, X-Frame-Options, X-XSS-Protection, Referrer-Policy
- **Request Size Limits** - Added 1MB body size limit to prevent DoS
- **Path Traversal Protection** - Added slug validation to prevent path traversal attacks

### Fixed

- **SQL Injection Vulnerabilities** - Fixed dynamic query building in List methods
- **Redis Blocking Commands** - Replaced KEYS command with non-blocking SCAN
- **Context Timeouts** - Added 5-second timeouts to cache operations
- **Session Memory Leaks** - Added cleanup goroutine for inactive sessions
- **MCP Protocol Compliance** - SSE endpoint now sends full URLs, proper JSON-RPC ping format
- **JSON-RPC Validation** - Added session_id and JSON-RPC version validation

### Added

- **Transaction Support** - All Create/Update/Delete operations now use transactions
- **Model Validation** - Validate() methods for all models (Document, Rule, Project, Failure)
- **Database Migrations** - Migration system with schema versioning
- **Connection Pool Monitoring** - Pool health monitoring with capacity warnings
- **Graceful Shutdown** - Configurable shutdown timeout with SIGQUIT support
- **Kubernetes Deployment** - Complete K8s manifests with HPA and PDB
- **API Documentation** - Comprehensive API.md with all REST endpoints
- **MCP Server CHANGELOG** - Separate changelog for MCP server

### Infrastructure

- **Dockerfile Improvements** - Version injection, CA certificates
- **Health Checks** - Liveness, readiness, and startup probes
- **Observability** - /version endpoint, Prometheus metrics, optional pprof
- **Resource Limits** - CPU/memory limits for all services

### Changed

- **MCP Server Documentation** - Enhanced README with security features and troubleshooting
- **Environment Configuration** - Fixed defaults in .env.example to match deployment

- **MCP Server README.md**
  - Added complete project structure including `internal/mcp/`
  - Expanded API endpoints documentation with all routes
  - Added database migration section
  - Added comprehensive security features documentation
  - Added development commands (fmt, lint, vuln)
  - Added troubleshooting section

- **MCP Server .env.example**
  - Reorganized with better section headers
  - Added profiling configuration options
  - Added health check timeout configuration
  - Added build information variables
  - Improved documentation for each setting

---

### Added

## [1.9.2] - 2026-02-07

### Fixed

- **Web UI Authentication** - Removed API key requirement for Web UI routes
  - Web UI (port 8093) is now publicly accessible without authentication
  - Added skip logic for `/`, `/index.html`, and `/static/*` routes
  - API endpoints still require valid API key
  - Health checks and metrics remain unauthenticated

## [1.9.1] - 2026-02-07

### Fixed

- **SSE Compatibility** - Fixed EOF errors with non-interactive clients
  - Added `WriteHeader(http.StatusOK)` for immediate header commit
  - Added `X-Accel-Buffering: no` for proxy compatibility
  - Added `Access-Control-Allow-Origin: *` for CORS
  - Send immediate ping event after endpoint to prevent client timeout
  - Better error handling on write/flush operations

- **PostgreSQL Array Scanning** - Fixed TEXT[] array scanning bug
  - Changed `AffectedFiles` from `pq.StringArray` to `pgtype.Array[string]`
  - Added `ToStringSlice()` and `ToTextArray()` helper functions
  - Compatible with pgx v5 driver

### Documentation

- **README.md** - Complete rewrite with MCP Server documentation
  - Installation and testing instructions
  - Environment variable reference
  - curl test examples
  - Deployment guide for production servers

## [1.9.0] - 2026-02-07

### Added

- **MCP Server** - Full Model Context Protocol implementation
  - `mcp-server/` - Complete Go-based MCP server
  - `mark3labs/mcp-go` v0.4.0 for protocol implementation
  - SSE transport for real-time client communication
  - Tools: `guardrail_init_session`, `guardrail_validate_bash`,
    `guardrail_validate_file_edit`, `guardrail_validate_git_operation`,
    `guardrail_pre_work_check`, `guardrail_get_context`
  - Resources: `guardrail://quick-reference`, `guardrail://rules/active`

- **Web UI** - Browser-based guardrail management
  - Document CRUD operations
  - Prevention rule management
  - Failure registry viewer
  - Project configuration

- **Production Deployment** - RHEL + Podman environment
  - PostgreSQL 16 for data persistence
  - Redis 7 for caching and rate limiting
  - Multi-stage Docker build with distroless image
  - Security hardening: non-root user (65532), read-only filesystem,
    dropped capabilities, SELinux labels

### Changed

- **Server Binding** - Changed from `127.0.0.1` to `0.0.0.0` for containerized deployment
- **Go Version** - Upgraded to Go 1.23.2 for mcp-go compatibility

### Infrastructure

- Example endpoints:
  - MCP: `http://localhost:8092`
  - Web UI: `http://localhost:8093`

## [1.8.0] - 2026-02-05

### Added

- Placeholder for v1.8.0 changes

## [1.7.0] - 2026-02-01

### Added

- **Claude Code Integration** - Full support for Claude Code skills and hooks
  - `scripts/setup_agents.py` - CLI tool to generate configurations
  - Skills: guardrails-enforcer, commit-validator, env-separator
  - Hooks: pre-execution, post-execution, pre-commit
  - `docs/CLCODE_INTEGRATION.md` - Complete setup guide

- **OpenCode Integration** - Full support for OpenCode agents and skills
  - `.opencode/oh-my-opencode.jsonc` configuration template
  - Skills: guardrails-enforcer, commit-validator, env-separator
  - Agents: guardrails-auditor, doc-indexer
  - `docs/OPENCODE_INTEGRATION.md` - Complete setup guide

- **Shared Prompts** - Reusable prompt components
  - `skills/shared-prompts/four-laws.md` - The Four Laws of Agent Safety
  - `skills/shared-prompts/halt-conditions.md` - When to stop and ask

- **Script-Based Workflows** - Documentation for large-scale operations
  - `docs/AGENTS_AND_SKILLS_SETUP.md` - Main setup guide
  - Large code review script examples
  - Batch execution with guardrails compliance
  - CI/CD integration patterns

- **Navigation Updates**
  - Updated `INDEX_MAP.md` with new AI Tools Integration category
  - Updated `TOC.md` with 3 new documents
  - Added scripts/ directory to navigation

### Changed

- **README.md** - Updated version to v1.7.0

### Statistics

- Documentation files: 28 → 31 (+3)
- New code files: 1 (setup_agents.py)
- New shared resources: 2 (prompt files)
- Total new files: 6

## [1.6.0] - 2026-01-18

### Added

- **TOC.md** - Comprehensive table of contents with file listings
  - Complete catalog of all 85 documents in the template
  - Organized by category (standards, workflows, examples, etc.)
  - Includes statistics: total files, category breakdowns, compliance status
  - Separate from README for cleaner navigation

### Changed

- **README.md** - Rewritten for clarity on what the Agent Guardrails Template is
  - Now clearly explains "What Is This?" concept
  - Better project overview and quick start guide
  - Improved from 220 to 320 lines for better readability
  - Clearer problem/solution overview
- **INDEX_MAP.md** - Added `toc` and `examples` keywords to Quick Lookup Table
  - Updated document counts (21 → 28 docs)
  - Updated all "Last Updated" dates
- **HEADER_MAP.md** - Added TOC.md and CHANGELOG.md sections
  - Updated status and last updated dates

### Improved

- Documentation clarity: README now clearly explains the template's purpose
- Discoverability: Separate TOC.md makes finding specific documentation easier
- Navigation: Updated maps reflect new TOC document
- User experience: Better first-impression for new visitors

### Statistics

- Documentation files: 28 → 28 (+0, reorganized)
- README lines: 220 → 320 (+100, +45%)
- TOC.md lines: 0 → ~350 (+350)
- Total documents cataloged: 85 files

---

## [1.5.0] - 2026-01-18

### Added

- CHANGELOG.md - Centralized release notes archive
- Examples directory with guardrails implementation examples in multiple languages
- Comprehensive release notes archiving from GitHub releases

### Changed

- All release notes now centralized in this CHANGELOG.md file
- GitHub releases now reference this file for full release notes

---

## [1.4] - 2026-01-16

Release tag: `v1.4` (the pre-3.8 tag spelling; there is no `v1.4.0` tag, and
this heading is written to match the artifact that exists rather than to
claim one that does not). Reconciled 2026-12-12 by scripts/check_version_truth.py.

### Added

- **docs/HOW_TO_APPLY.md** (432 lines) - Comprehensive guide with example AI agent prompts
  - Option A: Apply to existing repository detailed steps
  - Option B: Example AI agent prompts (5 ready-to-use prompts)
  - Option C: Create new repository with standards
  - Option D: Migrate existing documentation to guardrails structure
  - Verification checklist
- `how-to-apply` keyword to INDEX_MAP.md for easy discovery

### Changed

- **README.md** restructured for 500-line compliance
  - Reduced from 621 lines to 219 lines (65% reduction)
  - Quick start options link to detailed HOW_TO_APPLY guide
  - Preserved Template Contents and PROJECT README TEMPLATE

### Improved

- Token efficiency: 65% fewer tokens needed to read README
- Documentation organization: Better hierarchy with dedicated HOW_TO_APLY.md
- Agent-friendly prompts: Copy-paste ready prompts for common tasks
- Faster onboarding: Ready-to-use prompts reduce ambiguity

### Statistics

- Documentation files: 20 → 21 (+1)
- README lines: 621 → 219 (-402, -65%)
- HOW_TO_APPLY.md lines: 0 → 432 (+432)
- 500-line compliance: 17/20 → 21/21 (100%)

---

## [1.3] - 2026-01-16

Release tag: `v1.3` (the pre-3.8 tag spelling; there is no `v1.3.0` tag, and
this heading is written to match the artifact that exists rather than to
claim one that does not). Reconciled 2026-12-12 by scripts/check_version_truth.py.

### Added

- **docs/standards/TEST_PRODUCTION_SEPARATION.md** (558 lines) - Mandatory test/production isolation standard
  - Three Laws of Test/Production Separation
  - Environment separation requirements (databases, services, users)
  - Mandatory pre-code checklist
  - Code creation sequence (production first, then test)
  - Uncertainty handling protocol (always ask user)
  - CI/CD blocking checks
  - Examples, patterns, and anti-patterns
- **docs/workflows/AGENT_EXECUTION.md** (374 lines) - Execution protocol and rollback procedures
  - Standard task flow (5 phases)
  - Decision matrix
  - Rollback procedures (immediate, post-commit, post-push)
  - Commit message format
  - Error handling protocols
  - Verification checklists
- **docs/workflows/AGENT_ESCALATION.md** (413 lines) - Audit requirements and escalation procedures
  - Audit log requirements (what to log)
  - Log format standards
  - When to escalate to human
  - How to escalate (templates and scenarios)
  - Agent-specific guidelines (by category)
  - Compliance and violation reporting

### Changed

- **docs/AGENT_GUARDRAILS.md** - Restructured from 626 lines to 267 lines for 500-line compliance
  - Split into 3 focused documents
  - Added Test/Production Separation Rules section
  - CORE GUARDRAILS section retained
- **docs/workflows/CODE_REVIEW.md** - Added test/production separation review items
- **docs/sprints/SPRINT_TEMPLATE.md** - Added safety checks for completion gate
- **docs/workflows/INDEX.md** - Updated to 10 documents
- **docs/standards/INDEX.md** - Updated to 5 documents

### Security

- **CRITICAL:** All AI agents must verify test/production separation before deployment
- **BLOCKING VIOLATIONS** that halt deployment:
  - Deploying test code to production environment
  - Using production database for tests
  - Creating test users in production database
  - Writing test code that imports production secrets
  - Using production services for test execution
  - Sharing user accounts across environments

### Breaking Changes

- **MANDATORY:** All AI agents must now comply with test/production separation requirements
- Agents must ask user when uncertain about test/production boundaries
- Blocking violations prevent deployment when separation requirements not met

### Statistics

- Documentation files: 17 → 20 (+3)
- AGENT_GUARDRAILS.md: 626 → 267 lines (-359 lines)
- Total documentation lines: ~1,500 → 2,672 (+1,172)
- All documents now comply with 500-line maximum rule

---

## [1.1] - 2026-01-15

Release tag: `v1.1` (the pre-3.8 tag spelling; there is no `v1.1.0` tag, and
this heading is written to match the artifact that exists rather than to
claim one that does not). Reconciled 2026-12-12 by scripts/check_version_truth.py.

### Added

- Universal Agent Support framework
- By-Category Agent Guidelines covering:
  - Commercial API-Based Models (Claude, GPT, Gemini, Command R)
  - Open Source / Self-Hosted Models (LLaMA, Mistral, Qwen, DeepSeek, Phi, Falcon)
  - Multimodal Models (GPT-4V, Gemini Pro Vision, Claude 3, LLaVA)
  - Reasoning / Chain-of-Thought Models (o1, o3, DeepSeek-R1)
  - Agent Frameworks (CrewAI, LangChain, AutoGPT, LangGraph, Semantic Kernel)
- Model Compatibility Note section
- 30+ major LLM families explicitly supported
- All future models supported via generic patterns

### Changed

- **docs/AGENT_GUARDRAILS.md** - Major restructure
  - Replaced model-specific sections with category-based approach
  - Added Universal Requirements section for ALL LLMs and AI agents
  - Applicability table expanded with new model types
  - Enhanced compliance section

### Improved

- Scalability: Framework now supports any current or future AI model
- Maintenance: Category-based approach easier to maintain than model-specific
- Coverage: 99%+ of AI agents covered by category system

---

## [1.0] - 2026-01-14

Release tag: `v1.0` (the pre-3.8 tag spelling; there is no `v1.0.0` tag, and
this heading is written to match the artifact that exists rather than to
claim one that does not). Reconciled 2026-12-12 by scripts/check_version_truth.py.

### Added

- Initial stable release of Agent Guardrails Template
- **Core Documentation:**
  - docs/AGENT_GUARDRAILS.md (626 lines) - Mandatory safety protocols for all AI agents
- **Sprint Framework:**
  - docs/sprints/SPRINT_TEMPLATE.md - Task execution template
  - docs/sprints/SPRINT_GUIDE.md - How to write effective sprint documents
  - docs/sprints/INDEX.md - Sprint navigation
- **Workflow Documentation** (8 comprehensive guides):
  - TESTING_VALIDATION.md - Validation protocols
  - COMMIT_WORKFLOW.md - Commit guidelines
  - GIT_PUSH_PROCEDURES.md - Push safety procedures
  - BRANCH_STRATEGY.md - Git branching conventions
  - ROLLBACK_PROCEDURES.md - Recovery operations
  - MCP_CHECKPOINTING.md - MCP server integration
  - CODE_REVIEW.md - Code review process
  - DOCUMENTATION_UPDATES.md - Post-sprint doc updates
- **Standards Documentation** (4 guides):
  - MODULAR_DOCUMENTATION.md - 500-line max rule
  - LOGGING_PATTERNS.md - Array-based logging format
  - LOGGING_INTEGRATION.md - External logging hooks
  - API_SPECIFICATIONS.md - OpenAPI/OpenSpec guidance
- **GitHub Integration:**
  - .github/SECRETS_MANAGEMENT.md - GitHub Secrets guide
  - .github/workflows/ (3 CI/CD workflows)
  - .github/PULL_REQUEST_TEMPLATE.md - PR template with AI attribution
  - .github/ISSUE_TEMPLATE/bug_report.md - Bug report template
- **Navigation Maps:**
  - INDEX_MAP.md - Master navigation, find docs by keyword
  - HEADER_MAP.md - Section-level lookup
  - CLAUDE.md - Claude Code CLI guidelines
  - .claudeignore - Token-saving ignore rules

### Features

- Four Laws of Agent Safety
- Pre-Execution Checklist
- Git Safety Rules (8 rules)
- Code Safety Rules (7 rules)
- Guardrails: HALT CONDITIONS, FORBIDDEN ACTIONS, SCOPE BOUNDARIES
- Standard Task Flow (5 phases)
- Rollback Procedures (3 scenarios)
- Commit Message Format with conventions
- Error Handling Protocols (4 scenarios)
- Verification Checklist (pre-completion)
- Agent-Specific Guidelines for all major AI systems
- Audit Requirements
- Escalation Procedures

---

## Version Management

### Version Numbering

This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html):

- **MAJOR**: Incompatible API changes
- **MINOR**: Backwards-compatible functionality additions
- **PATCH**: Backwards-compatible bug fixes

### Release Process

1. Complete all changes
2. Test and validate
3. Commit changes with conventional commit message
4. Update CHANGELOG.md
5. Create version tag: `git tag v1.X.X`
6. Push tag: `git push origin v1.X.X`
7. Create GitHub release with `gh release create`

---

## Links

- **Releases:** [GitHub Releases](https://github.com/TheArchitectit/agent-guardrails-template/releases)
- **Documentation:** [index-map.md](index-map.md)
- **Issues:** [GitHub Issues](https://github.com/TheArchitectit/agent-guardrails-template/issues)

## [3.6.0] - 2026-08-22

### Added
- Atlas Cloud open-source sponsorship integration (Starter tier, $50/mo credits)
- `docs/integrations/atlas-cloud.md` — how to route AI-backed checks through Atlas
- `.env.example` — `ATLAS_BASE_URL`, `ATLAS_API_KEY`, `ATLAS_MODEL`, `LLM_PROVIDER=atlas`
- `.github/FUNDING.yml` — GitHub Sponsors button
- Powered by Atlas Cloud badge in README (required to keep grant active)

### Changed
- README completely rewritten — clean, human, reflects actual lowercase file structure
- Removed 21 stale UPPERCASE file references that didn't exist
- Consolidated project structure section to match actual repo layout
