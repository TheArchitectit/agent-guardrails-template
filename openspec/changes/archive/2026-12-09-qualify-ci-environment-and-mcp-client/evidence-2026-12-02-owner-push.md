# Owner push qualification evidence — 2026-12-02

Source revision: `9526fe32ff1c83c8dcb9ca7356a15db368944e34`.

## Task 1.3a: owner runner and static fork guard

The trusted owner push passed the trusted-main isolation job on
`ci-host-a-guardrails`
([job log](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46899341355/job/143524314611)). The exact-SHA Regression Guard job passed on
`ci-host-a-guardrails-spare2`
([job log](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46899341015/job/143524312180)); it includes
`test_every_job_needs_the_guard`, `test_missing_fork_guard_fails`, and
`test_reusable_callee_must_keep_fork_guard`.

The fail-closed [offline per-job matrix](fork-guard-matrix.md) evaluates all
56 jobs in the seven PR-triggered workflows, plus the current and immutable
pinned reusable called jobs. Its synthetic contexts cover owner and consumer
same-repository PRs, owner and consumer foreign-head PRs, trusted push, and
the manual-only workflow-dispatch case. A PR merge ref is modeled. The pinned
revision is
`e9f49cf59e088d15e48c9e55fc2b84bb147a2418`; its workflow blob SHA-256 is
`418be1af6ae525e2deebd6c3e4d89b2233b8d08365b1a3cdfd22bc24b6d07465`. The
working-tree callee differs and is independently included. The pure offline
evaluator reports owner/consumer foreign-head jobs ineligible, normal
same-repository PRs and trusted pushes eligible, and the manual-only caller
ineligible on both PR and push. Its manual-dispatch path is eligible. It reads
workflow configuration only; it does not check out or execute PR code.

The static R19-13 gate also passed at this checkout:
`python3 scripts/check_runner_isolation.py` reported 11 workflows, 61 routed
jobs, seven PR workflows with guards on every job, and the trusted-main
isolation posture. This proves owner-path configuration and static guard
behavior; no live consumer fork PR was run. Task 1.3a is evidenced. Task 1.3b
and parent task 1.3 remain open until a consumer's live fork event is observed.

## Exact-SHA deterministic protocol receipt

The CI-HOST-A worker artifact was independently downloaded and its Ed25519
signature, active Actions key, repository/check/run attempt/ref binding, and
receipt were verified. LAB-HOST-5 ran the offline QEMU/KVM worker harness and built
image `sha256:1d7abfce79693b0ae16d4b2c313245e14a5fcae1e4fdb4e136912d6f5b65b783`.
The fixed protocol probe passed `initialize`, listed 50 tools, and received
nine results from the benign `guardrail_advisor_list` call. Guest cleanup
removed the only created resource. Codex/model use was `not-run`.

Receipt: [CI-HOST-A worker artifact](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46899341543/artifacts/15615717007)
· run `46899341543`, attempt `1`, check `143524314502`
· artifact ZIP SHA-256 `6e1c5166afb85432401eafce045895a2ad33cd8b16695b238ec7b3ed6d552a83`
· signed receipt SHA-256 `6edb7f9826c2b0c4ae6cac33fcd6e035cc1cbcefa7311eeb6a0788047da4f5be`.

This is exact-source deterministic protocol evidence for the CI-HOST-A-to-LAB-HOST-5
worker path. The historical actual Codex-client run remains the task 2.2
evidence; this source revision does not repeat it. The deterministic probe
does not imply a model invocation.

## Task 2.3 and 2.4: same assertions across environments

The production Dockerfile is built in each documented environment and checked
with the same MCP initialize/list/benign-call assertions. The harness differs
by environment: local and GitHub-hosted runs use the public harness; CI-HOST-A
submits work through the immutable signed-worker path. The evidence does not
claim byte-identical launchers or reproducible OCI digests.

- **GitHub-hosted:** proof workflow revision
  `907d6192a6f15a8bbc72b13c26078020e4146700` tested source
  `9526fe32ff1c83c8dcb9ca7356a15db368944e34` on runner `GitHub Actions
  1000032637`, `ubuntu-latest` / Ubuntu 26.04, with the selector unset and
  rootless Podman. The probe passed with nine advisor results; model use was
  `not-run`, and cleanup passed. The hosted run's log-pattern check is recorded
  in its internal receipt; this environment did not run the layer/context scan.
  Image digest:
  `sha256:475dc678ed08d5b034178a4dfbd4090bc47dd33ef0c9b641f7c8e20df4eb239b`.
  [Internal, access-controlled job log](https://github.com/TheArchitectit/guardrails-ci-qualification/actions/runs/46913886940/job/143576433750)
  · [internal artifact 15624122011](https://github.com/TheArchitectit/guardrails-ci-qualification/actions/runs/46913886940/artifacts/15624122011).
- **LAB-HOST-5 local:** rootless Podman 5.6.0 tested the same source and probe;
  the image digest was
  `sha256:45369fc3dc47195f39a0106ef6161824a5379101d2b3c920f6bde79640918023`.
  The protocol passed with nine advisor results, model use was `not-run`, and
  cleanup passed. The layer/config review covered 20 final layers/config and
  six nonempty context/build/app/protocol/Postgres/Redis logs. Two synthetic
  markers and two excluded paths had zero findings. The layer/config/context
  and runtime-log inspection belongs to this LAB-HOST-5 run. See the
  [internal, access-controlled LAB-HOST-5 image audit](https://github.com/TheArchitectit/guardrails-ci-qualification/blob/e668a8e7aa6031f6749d9c142acfa07fa7c5cb28/evidence/lab-host-5-mcp-image-audit-9526fe32.md).
- **CI-HOST-A registered self-hosted path:** the exact-source signed worker
  receipt above records the CI-HOST-A submission and LAB-HOST-5 guest result, including
  signature and run binding, protocol result, image digest, and guest cleanup.

Two earlier GitHub-hosted harness attempts are recorded as failures, not
passes: [internal run 46912790724](https://github.com/TheArchitectit/guardrails-ci-qualification/actions/runs/46912790724)
failed metadata validation, and [internal run 46913071792](https://github.com/TheArchitectit/guardrails-ci-qualification/actions/runs/46913071792)
failed receipt parsing. The later successful run is the evidence of record.

The
[internal, access-controlled hosted image review](https://github.com/TheArchitectit/guardrails-ci-qualification/blob/2a6e304846d71af41c692cf4bc92bbdcf19af84f/evidence/hosted-mcp-image-qualification-2026-12-02.md)
retains the hosted protocol, receipt, log-pattern, and cleanup results. The
internal LAB-HOST-5 audit retains the layer/config/context and runtime-log scan.
Together these close the bounded task 2.3 cross-environment deterministic
flow and task 2.4 leakage/build-context review; the receipts are exact-source
qualifications and do not close task 1.3b.

## Independent review

The lead downloaded the hosted artifact, checked its archive hash against
GitHub's metadata, and verified the CI-HOST-A job's signed LAB-HOST-5 receipt against
the infrastructure public key. The local runtime archive's configuration
hash matched the tested image ID. Each of its 20 layer hashes matched the
configuration. The three paths passed the MCP assertions for the source
identified above. The tool inventory count of 50 comes from the signed worker.

On LAB-HOST-5, the updated requirement passed all 74 checks in OpenSpec 2.2.0
strict mode. The documentation review checked internal files, changed heading
anchors, the document length policy and its self-test. The push-range gates
used the pinned Gitleaks scanner and repository lint checks. Reviewers also
checked R19-13 and regenerated the matrix against the qualified workflow
source. The [private qualification repository](https://github.com/TheArchitectit/guardrails-ci-qualification)
retains the lab evidence.

Task 3.2a records this review. Task 1.3b still needs a live consumer fork
event, so the qualification stays active and task 3.2b stays open.
