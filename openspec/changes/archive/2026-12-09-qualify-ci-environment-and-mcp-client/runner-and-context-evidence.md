# Runner assignment and Docker build context on v3.8.16

The lab checked the published source on December 1, 2026. Both the annotated
tag and the tested inputs resolve to `d755cb3be051d803b2ff3536b54ba468dfff70df`.
[Release](https://github.com/TheArchitectit/agent-guardrails-template/releases/tag/v3.8.16)
· [Source](https://github.com/TheArchitectit/agent-guardrails-template/tree/d755cb3be051d803b2ff3536b54ba468dfff70df)

## Configured runner and fork PR evidence

The GitHub API returned `["self-hosted","Linux","X64","guardrails-ci-host-a"]` for
`CI_RUNNER_LABELS`. The trusted-main push ran on `ci-host-a-guardrails-spare2`.
Its isolation probe, attestation validation and cleanup passed. The regression
job on `ci-host-a-guardrails` also passed the source and fixture checks for the
fork guard. [Trusted-main job and log](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46807235234/job/143208214585)
· [Regression Guard job and log](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46807235092/job/143208213575)

Task 1.3 is open. The recent PRs used branches in this repository. The two
historical external-head PRs predate these workflows and have no check runs.
Closing the task requires a real fork PR against this workflow revision,
with each applicable private job recorded as skipped before runner assignment.
[Recent same-repository PR](https://github.com/TheArchitectit/agent-guardrails-template/pull/43)
· [Historical PR 2](https://github.com/TheArchitectit/agent-guardrails-template/pull/2)
· [Historical PR 3](https://github.com/TheArchitectit/agent-guardrails-template/pull/3)

## Docker build context on the three lab hosts

On each host a Docker CLI sent the synthetic source tree through its normal
build-context filtering to a temporary loopback HTTP receiver. The test read
the transmitted tar, checked that all ten excluded paths were absent, and
found all five required inputs plus the Dockerfile. The receiver deliberately
closes the connection after receiving the archive. Image builds and MCP runtime
acceptance have separate receipts. [Test](../../../../tests/test_mcp_docker_context_transport.py)
· [Fixture](../../../../tests/mcp_docker_context_fixture.py) · [MCP worker receipts](evidence.md)

```sh
MCP_DOCKER_CONTEXT_REQUIRE_CLI=1 python3 -m unittest discover -s tests -p test_mcp_docker_context_transport.py -v
```

| Lab host | Docker CLI | Python | Result | Output and SHA-256 |
| --- | --- | --- | --- | --- |
| LAB-HOST-3 | 29.7.2 | 3.12.13 | 1 passed | [Log](receipts/v3.8.16-context/lab-host-3.txt) · `66c36b16082ed3e553addc4d7ed30bae063792d9d1c9c7d007157627576631bd` |
| LAB-HOST-4 | 29.2.1 | 3.12.14 | 1 passed | [Log](receipts/v3.8.16-context/lab-host-4.txt) · `07142a21569341c7b02c21db15e035ae98dc4c4210c307d307b644f1826be3ec` |
| LAB-HOST-5 | 29.2.1 | 3.12.12 | 1 passed | [Log](receipts/v3.8.16-context/lab-host-5.txt) · `8817e043570d44d723e8f2cf5e406f645551cf5be3b11cad4d583d3ea30493c2` |

LAB-HOST-3 and LAB-HOST-4 both reported `localhost.localdomain`. Their distinct SSH host
keys and Tailscale peer identities matched the aliases used to run the tests.
All three runs used a unique temporary directory and required a real Docker
CLI. Each log records the hashes of the test, fixture, and production
`.dockerignore`, and confirms the test directory was empty on exit.
The command used an unprivileged loopback receiver without a container engine.

## Go advisory evidence

The dedicated CI-HOST-A job ran the 13 classifier tests and scanned 35 roots with
`govulncheck v1.10.0`. Its summary records zero findings on source call paths,
zero at imported-package level, and four at module level
(`GO-2026-5932`, `GO-2026-6860`, `GO-2026-6866`, `GO-2026-6911`).
The downloaded artifact's SHA-256 matched GitHub's digest
`cab3e0a0b0547349bde47324a1fb5a1e0216c1a69ff40c0f0f2c5e2580779812`.
At the historical source SHA `d755cb3be051d803b2ff3536b54ba468dfff70df`,
the retained LAB-HOST-5 and hosted receipts cover only named security-matrix tests;
they do not establish a three-environment Go advisory comparison. The later
v3.8.17 source SHA `238107210fa7ddfc9770a27fa3e843674284e12d` now has
separately recorded GitHub-hosted, CI-HOST-A, and LAB-HOST-5 advisory parity. See the
[task 1.4b parity record](task-1.4b-parity-evidence.md) for that exact-SHA
comparison. This newer evidence does not revise the historical v3.8.16 result
above.
[CI-HOST-A job and log](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46807235204/job/143208214033)
· [Redacted scanner artifact](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46807235204/artifacts/15569251719)

## Owner repository direct push and offline foreign-head matrix

The exact-source owner receipts, current and pinned reusable-workflow guard
results, and the remaining live consumer-event gap are recorded in the
[task 1.3 evidence](evidence-2026-12-02-owner-push.md#task-13a-owner-runner-and-static-fork-guard).
The [per-job matrix](fork-guard-matrix.md) is offline expression evaluation
only. It supplements the historical fork-event record above; it does not
replace the consumer live-event acceptance criterion.
