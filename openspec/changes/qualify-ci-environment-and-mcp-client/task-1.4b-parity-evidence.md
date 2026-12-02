# Task 1.4b deterministic parity evidence

## Scope and source

This record covers deterministic checks at v3.8.17 source SHA
`238107210fa7ddfc9770a27fa3e843674284e12d`. Workflow source is authoritative;
these observations do not certify another source revision. The records below
separate the canonical local suite, direct workflow commands that sit outside
that suite, and CI-only behavior.

## CI-HOST-A execution

The complete local and hosted summaries, normalized advisory hashes, and retry
context are also recorded in the access-controlled
[qualification report](https://github.com/TheArchitectit/guardrails-ci-qualification/blob/1746ad4033391027d713cbb2076a4193b158f1ae/evidence/v3.8.17-advisory-parity.md).
The public summary below includes the evidence needed to interpret the results
without that repository.

The [Team Validation run](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848285)
completed on the exact SHA. Its [Local CI parity job](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848285/job/143223768238)
ran on runner and machine `ci-host-a-guardrails`; `bash scripts/run_local_ci.sh`
ended with `Local CI checks passed.` It ran Python 3.11.17 and Go 1.26.11
linux/amd64. The local advisory scan used govulncheck v1.10.0 against
`https://vuln.go.dev`, whose version output reported database updated
`2026-11-24 15:56:00 +0000 UTC`. Its summary had zero source-call-path findings,
zero imported-package findings, and four module-only IDs:
`GO-2026-5932`, `GO-2026-6860`, `GO-2026-6866`, and `GO-2026-6911`.

The local Python suite totals were: `tests` 80 passed and 1 skipped (28
subtests passed; 81 collected, floor 11); `tests/regression` 16 passed (16
subtests; 16 collected, floor 1); `scripts` 294 passed (68 subtests; 294
collected, floor 100); and `examples/python/tests` 32 passed (32 collected,
floor 30). Go discovery reported 907 tests in `mcp-server` (floor 250), 12 in
`cmd/team-cli` (floor 8), and 11 in `examples/go` (floor 10); all three
inventory entries ran their declared tests and builds. The sole skip was
`tests/test_mcp_docker_context.py::DockerContextTests::test_local_only_files_are_excluded_and_build_inputs_remain`:
the test is explicitly skipped unless a live Docker or Podman engine is
selected. The Docker CLI context-transport test did run. No container engine
was started by the canonical script.

The local-ci-parity job ran the eight event-aware gate headings before the
canonical local suite. Their headings, in order, were: `Changed-file scope
summary`; `Verified Gitleaks history scan`; `.env file check`; `Credential file
check`; `Hardcoded secret pattern check`; `Changed-path and forbidden-file
checks`; `Commit message format (workflow advisory)`; and `AI attribution check`.

The nine canonical `scripts/run_local_ci.sh` headings, in order, were:
`Approved AIGGP charset gate and self-test`; `Documentation line-cap and
internal-link gates`; `Team CLI fixture smoke checks`; `Python discovery gate
and self-test`; `Deterministic Regression Guard gates`; `Every Python inventory
suite`; `Go module discovery gate and self-test`; `Go advisory classifier and
pinned vulnerability scan`; and `Every Go inventory module`. These markers
record the commands reached; `Local CI checks passed.` records completion.

The same exact source was also exercised on LAB-HOST-5 in an isolated full Git
checkout. `bash scripts/run_local_ci.sh` exited 0 and printed
`Local CI checks passed.` Its log SHA-256 is
`6fdbc85ddcc3f9386786ddd09b5c6e7afc375f632afb49a25a7867460f07a0b4`. The
results matched the CI-HOST-A canonical log: the seven Python/Go discovery counts
and floors were identical, Docker CLI transport passed, and only the opt-in
Docker/Podman engine test was skipped. The first attempt failed when concurrent
Podman mounts used an exclusive SELinux `:Z` relabel; a sequential retry using
shared `:z` labeling passed. Both attempts and the corrected retry are retained
in the qualification evidence. LAB-HOST-5's separate scanner summary is byte-equal
to the CI-HOST-A and hosted summaries (SHA-256
`40f3f05e2283588ccb8ea8189d96b3f6ae89d260e1a0709b3c828e85d166463c`). The
direct LAB-HOST-5 outputs and retry context are summarized here so the report does
not rely on a private evidence folder.

The [Go Source Advisory Gate run](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848318)
completed on the same SHA. Its [Go advisory job](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848318/job/143223767778)
ran on `ci-host-a-guardrails-spare2` / `devgate-runner-ci-host-a-guardrails-spare2`,
with Go 1.26.11 linux/amd64 and Python 3.11.18. All 13 classifier fixtures
passed; the scanner analyzed 35 roots and produced the same 0/0/4 reachability
counts. The [redacted summary artifact](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848318/artifacts/15571402947)
was downloaded and its SHA-256 matched the GitHub API digest:
`8b8b540d6964968bf013b94b47b9691f21d42b4a409dbdb1b3deb80b0407e8bf`.
The artifact omits traces and source locations. The CI-HOST-A Go advisory job log
SHA-256 is `f005722d74558df9a8469df6d76ebe4d3ed1907834ecf1e6a18d3e5d81af9a9b`.

## GitHub-hosted default-fallback execution

An access-controlled proof workflow ran the same released template source SHA
`238107210fa7ddfc9770a27fa3e843674284e12d`; the proof-workflow revision was
`58218288242b655aaee52ad46d0565c1cda079c5`. Its [hosted parity run](https://github.com/TheArchitectit/guardrails-ci-qualification/actions/runs/46892361612)
and [Go advisory job](https://github.com/TheArchitectit/guardrails-ci-qualification/actions/runs/46892361612/job/143499547804)
recorded `CI_RUNNER_LABELS` unset and asserted `RUNNER_ENVIRONMENT=github-hosted`.
The runner banner identified `GitHub Actions 1000032633`, Ubuntu 26.04
(`ubuntu-26.04`), image version `20261122.9.1`. Its scanner analyzed 35 roots
with govulncheck v1.10.0 / protocol v1.0.0 and reported the same 0/0/4 counts
and four module-only IDs as CI-HOST-A. The raw redacted summary is byte-identical
to the CI-HOST-A artifact: SHA-256
`40f3f05e2283588ccb8ea8189d96b3f6ae89d260e1a0709b3c828e85d166463c`;
normalized JSON SHA-256 is
`369670de6c98e9c5be46d10181e0f315c36cf867662e1101afde9aab54f35667`.
The hosted job log SHA-256 is
`6ccf235f6bfe75fe354f73bc9453a938f220071b1c5220422f0358cb16f60608`.
The proof run is human-accessible to the authorized account; this report states
the source SHA, runner selection, outputs and hashes so readers do not need
access to that repository to understand the result. Its raw scan JSON was
temporary and removed, so no vulnerability database timestamp is claimed.

## Advisory documentation scans

The [Documentation Standards run](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848334)
ran on this source SHA. The [required-sections job](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848334/job/143223768299)
reported 641 advisory diagnostics across 339 distinct tracked Markdown files:
319 missing `## Overview` and 322 missing `Last Updated:`. The [trailing-whitespace job](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848334/job/143223768274)
reported 24 distinct tracked Markdown files. Its full path set matches a direct
scan of the 906 tracked Markdown files at this SHA. The exact-SHA hosted proof
also emitted 641 required-section diagnostics across 339 files and the same 24
whitespace paths. Sorted diagnostic output hashes match across environments:
`d6fa01c58d4669dc03d16b495ab485fdfaf90af523f670812c4944a3fe63f78f` for the
641 requirement lines, and
`1337065d4ced7cea9c0e950acd6c40bcdd570150c7e2895f9cacf0af9d564b6f` for the
24 whitespace paths. Both jobs succeeded because their workflow checks are
informational; these observations do not represent blocking documentation
gates. The hosted proof job link above requires access to its qualification
repository; its summary is reproduced here for readers without that access.

Neither scan is run by `scripts/run_local_ci.sh`. Their source shell blocks can
be run manually, but they are not a canonical local pass. The Go advisory scan
is covered both by the canonical script and by its dedicated Actions workflow.

## Checks outside the canonical local wrapper

The [Regression Guard run](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848236)
completed on the exact SHA. Its [native regression job](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46811848236/job/143223767528)
printed `No potential regressions detected`; the separate failure-registry
step printed `Found 1 active failure(s) in registry` and succeeded. These
steps are outside `scripts/run_local_ci.sh`. The event-bound regression scan
uses `scripts/regression_check.py` with event base/head SHAs; a local
reproduction needs an explicit valid range and must not claim event parity.
The registry count is informational and is not a zero-failures assertion.

The Team Validation `Build CLI` workflow step runs `cd cmd/team-cli && make
build`. The `cmd/team-cli` Go module inventory also has its declared test and
build commands in `scripts/run_local_ci.sh`; the local log records the module's
`make build` command succeeding. The workflow's CLI binary artifact upload is
CI-only.

## Reproducible event-range checks outside the wrapper

On LAB-HOST-5, the push range from
`d755cb3be051d803b2ff3536b54ba468dfff70df` to
`238107210fa7ddfc9770a27fa3e843674284e12d` passed
`scripts/run_local_event_gates.sh` with the supplied arguments:

```sh
bash scripts/run_local_event_gates.sh --event push \
  --base-sha d755cb3be051d803b2ff3536b54ba468dfff70df \
  --head-sha 238107210fa7ddfc9770a27fa3e843674284e12d
```

It reported 7 documentation paths and 0 code paths, a clean Gitleaks result,
no forbidden files, 16 forbidden-file fixtures passing, conventional commit
messages, and zero attribution findings across one commit. The event log
SHA-256 is `4fcadb82834c8b73566a59759fa9265c25b847e99bda5d0e1fde687fe68517ad`.

`regression_check.py` is not invoked by either canonical wrapper. On LAB-HOST-5 it
was run directly on the same range in JSON and human-readable modes; both exited
0, the JSON reported an empty issue list, and the human output reported no
potential regressions. The JSON and human output SHA-256 values are
`95a06fbf5eccfb5acb96f0e89773b95a49da34f568660a58fae0fac09e22e994` and
`45d026868f2828dad69ad0e51ea5d492897deedc7243fc1173656b04e0904697`.
The workflow's inline failure-registry step was also evaluated on CI-HOST-A: it
reported one active row and succeeded as an informational step. To reproduce
the direct checker with a valid event range:

```sh
python3 scripts/regression_check.py --base BASE_SHA --head HEAD_SHA --json
python3 scripts/regression_check.py --base BASE_SHA --head HEAD_SHA
```

The exact source command and selected range must be supplied; an arbitrary
local HEAD or a no-range invocation is not event parity. `Check Failure
Registry` is an inline workflow count, not a separate script. Its current
source command can be reproduced with the same registry file:

```sh
REGISTRY_FILE=.guardrails/failure-registry.jsonl
ACTIVE_FAILURES=$(grep -v '^#' "$REGISTRY_FILE" | grep '"status":"active"' | wc -l)
printf 'Found %s active failure(s) in registry\n' "$ACTIVE_FAILURES"
```

The observed count of one does not fail that informational workflow step.

## Evidence boundary and remaining checks

The hosted proof job link is in an access-controlled qualification
repository. This record includes its source and workflow SHAs, runner selection,
outputs, and normalized hashes so readers can understand the result without
access to that repository. A local result is not evidence that a hosted runner
was assigned, and a green hosted job is not evidence of a CI-HOST-A machine
assignment. Event payload semantics, fork eligibility, PR comments, GitHub
artifacts and summaries, runner attestation, and release tag/publication
behavior remain CI-only.

The exact-SHA GitHub-hosted, CI-HOST-A, and LAB-HOST-5 advisory summaries are byte-identical.
All three canonical runs have the same seven inventory counts and floors,
positive completion markers, and passing Docker CLI transport. Each has the
same one optional daemon-test skip. The three documentation advisory outputs
also match after normalization. The event-aware outputs match on the same push
range. Task 1.4b and parent task 1.4 are complete after lead review; tasks 1.3,
2.3, 2.4, and 3.2 remain open.
