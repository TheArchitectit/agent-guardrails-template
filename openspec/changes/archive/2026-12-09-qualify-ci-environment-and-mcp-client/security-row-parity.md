# Named security checks across three environments

The comparison uses the 29 `security-matrix-*` jobs in Team Validation. Run
`python3 scripts/run_local_security_matrix.py` from a trusted checkout to
execute the workflow's own shell steps locally. The same command can run on
a GitHub-hosted runner. On CI-HOST-A, each job runs directly from the native
workflow. [Local command and prerequisites](../../../../docs/ci/local-validation.md#named-security-checks)

For each row, collect every package-qualified Go test and subtest with its
outcome. Validate that every started test finished, that each package had
tests, and that all expected rows completed. The credential-issuance helper
validates structured Go events for its ten tests and prints their names before
running its CLI checks. The mutation check intentionally runs failing controls
inside its test process. Its Go package and outer test outcomes determine
the job result.

Sort by job ID, package, test name and outcome. Hash one UTF-8 line per
execution with tab-separated fields and an LF terminator. Counts include
both parents and subtests. Timing, log order and temporary paths are outside
the comparison.

## Qualification results

On December 1, 2026 (Central time), all three environments executed template
commit [`0eaed94fc91625a451fa24949cbfd2b6720b7a00`](https://github.com/TheArchitectit/agent-guardrails-template/commit/0eaed94fc91625a451fa24949cbfd2b6720b7a00).
All **29 rows passed** in each environment. They selected the same
194 top-level Go tests and 268 subtests per environment.
The normalized inventory contained 462 records in each run and had the same
SHA-256 in all three, `9f0d7c568424be3ae7d9ca787db8999c8ba1d7692cebf48152cef9582502f120`.
No security job, test, or package result was skipped, failed or cached.
The 28 previously unqualified rows also matched their native CI-HOST-A test
identities from released commit `2cdc679933d7607ff9f89be1cbf89534824c5cf7`.
[Released baseline](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46799048797)

| Environment | Verified execution and evidence |
| --- | --- |
| Local Linux | LAB-HOST-5, rootless Podman 5.6.0, Python 3.13.5, PyYAML 6.0.4, Go 1.26.11. The first setup attempt stopped before the suite when system Python rejected a global pip install. The virtual-environment retry passed in 10m 22s. SHA-256 of the successful log: `2b5c41f021b010d1295f0dd6b1db5ad2783cb42f48ee0fe879c77040776e2485`. |
| GitHub-hosted | `CI_RUNNER_LABELS` was unset. GitHub assigned `GitHub Actions 1000032627` on Ubuntu 26.04 with Python 3.11.18, PyYAML 6.0.4 and Go 1.26.11. The separate proof checkout verified the template SHA before running the adapter. [Hosted job log](https://github.com/TheArchitectit/ci-runner-selector-proof-20261127/actions/runs/46805463390/job/143202263290) · [Proof workflow](https://github.com/TheArchitectit/ci-runner-selector-proof-20261127/blob/9c7b6c9e214371f1f162f522804f734b5b8b77dd/.github/workflows/hosted-local-ci.yml) |
| Self-hosted | All 29 native jobs used Go 1.26.11 on the CI-HOST-A Guardrails pool. Each job link below identifies the check, and its setup banner identifies the runner and machine. [Team Validation](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391) |

The [v3.8.16 release receipt](https://github.com/TheArchitectit/agent-guardrails-template/releases/download/v3.8.16/security-row-parity.json)
retains the repeated comparison on the release commit, including every
row-qualified test identity and its outcome, the local log digest, and both
CI job locations. These security checks cover Linux. Fork-PR eligibility,
other local advisory checks and cross-host image qualification are tracked
in the [remaining tasks](tasks.md).

| Native CI-HOST-A job and log | Runner | Top-level | Subtests | Row inventory SHA-256 |
| --- | --- | ---: | ---: | --- |
| [audit-durability](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181080) | `ci-host-a-guardrails-spare2` | 2 | 0 | `43e58469fe8231747bbf6a81caa2fe1e259401fa94b7226be128f8b9d2c79d78` |
| [clientip-trust](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181264) | `ci-host-a-guardrails-spare1` | 8 | 11 | `1b81fd4f113e15d59fc7304ad6a5b3691a8dff1b64ccb70528b25405609a0a18` |
| [controlplane-evidence-retention](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181163) | `ci-host-a-guardrails-spare1` | 20 | 8 | `b411273586e7e4a3cbfc44395948b50f6307df19e0c9565fc20a0944398ff53d` |
| [cors-preflight](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181289) | `ci-host-a-guardrails-spare1` | 4 | 9 | `b4cd012c4eb31765e7e773afcc34dfa014bb06827d9d2f22012f394a33722329` |
| [credential-issuance](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181837) | `ci-host-a-guardrails` | 10 | 0 | `e4638f8fbb415cd135646b3d4999c05d978d1e2f720d2db07a56b56bc50b9d34` |
| [credential-validity](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181367) | `ci-host-a-guardrails-spare2` | 5 | 0 | `3fa5435aa5340488ec37e7ced2dfb22e6f126f0bf1c45544c735f176e193472a` |
| [debug-binding](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181031) | `ci-host-a-guardrails-spare1` | 4 | 0 | `f1825682e531a8351a1c444b877cb490208b43e7433839e230e1cb3a48056aea` |
| [default-credentials](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181700) | `ci-host-a-guardrails` | 3 | 5 | `32eda00022daca4de129a922f468ab7129e357ddac026a09df4020767d6b445f` |
| [exposure-registry](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181438) | `ci-host-a-guardrails-spare2` | 7 | 0 | `c298b1e960796ef7a28c02544e86a83e0db3fdfeb67ea4ad5857f8263552e727` |
| [ingress-posture](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181689) | `ci-host-a-guardrails-spare2` | 4 | 23 | `004b4ebe213734e76b0e5a63e5ef7a69865d9b11401c8f445eeada7ec72a0ed7` |
| [legacy-acceptance](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181132) | `ci-host-a-guardrails` | 5 | 20 | `9fb1ccc84fb2c5e23d5f8d58b034db901cfce54b3a21819481a3debe0bb18222` |
| [mcp-fullpath-authz](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181409) | `ci-host-a-guardrails-spare2` | 7 | 10 | `6b5c5abf5176fbe7998308624dbb225db131a79b60dac65202fb7f306d02413e` |
| [mutation-kill](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181123) | `ci-host-a-guardrails-spare1` | 2 | 52 | `32f045408b1d9b4abc01674bbd6742d05486c55408789713c2dfe12ae5fae4b8` |
| [readiness-lifecycle](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181266) | `ci-host-a-guardrails-spare1` | 8 | 0 | `2964c4dbf5143088be61adbc8836f4e4163aad8d451daf1409ca55c925c493d1` |
| [registry-failclosed](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181294) | `ci-host-a-guardrails` | 17 | 0 | `d1697db7b239aff9f959e735e96b377b707959ee3d0f7b7c7d819c4f4926211a` |
| [resource-permission](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181555) | `ci-host-a-guardrails-spare2` | 3 | 0 | `47cece1fac0942f74720959d53869d712245660e0cee2d019cb90b5654eaf5d4` |
| [rotation-audit](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181530) | `ci-host-a-guardrails-spare2` | 8 | 0 | `786e2f1a7bb097557880b5b4ab23c37c3a8a20a5019a812ee95810651fa7de6f` |
| [secret-redaction](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181279) | `ci-host-a-guardrails-spare2` | 11 | 19 | `69318099d56be0e38427f7f01de22b2d3d8612a2cc1b505e34fb25bc8917999b` |
| [secret-sources](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181190) | `ci-host-a-guardrails-spare2` | 9 | 4 | `017d93722c88e6c6d61c6791631c0f0a7c454e89b3ac9ee166df9d4360b0f70d` |
| [security-headers](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181153) | `ci-host-a-guardrails-spare1` | 4 | 12 | `435fcb60b75c2d14f4c530d7cc1494f52b645e0d5b3e4c543287f62bf5fdda7d` |
| [spa-confinement](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181345) | `ci-host-a-guardrails-spare2` | 2 | 8 | `a7963ba53671a8739afd1d47002a987d2f9cc43daffddd38206f76650dee28ff` |
| [static-asset-bypass](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181227) | `ci-host-a-guardrails` | 3 | 18 | `6fb1b5aad3e661c89afdd2524e29fe93633cfd27755ac556e0d9de014ad8ef51` |
| [storage-transit](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181094) | `ci-host-a-guardrails` | 2 | 9 | `822ba8a9f8fe9650f29ad4841f321084d9e0e5902055e5b1012aed76ea9ec7df` |
| [tool-schema-handler](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181076) | `ci-host-a-guardrails-spare1` | 2 | 0 | `b444fc09317869dc37f2aafc35c156dc3ad2047bc1acf69e8d650fe691d46b0f` |
| [verifier-key-strength](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181047) | `ci-host-a-guardrails-spare1` | 5 | 4 | `03aa87178b764a2de226170530c8b072b1ca1b329881d58366e919def918ac47` |
| [web-failclosed](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181158) | `ci-host-a-guardrails-spare2` | 10 | 31 | `0c881ae5cf0f812fb256a4250820fceb576e8e323b8d6134fa515935444589e3` |
| [webhook-atrest](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181480) | `ci-host-a-guardrails-spare2` | 19 | 5 | `6401fc7b7e96ac94b29c934c8d0e8efdd4fa1e11803c4d7866eb9b0f26c5c2ea` |
| [webhook-rotation](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181295) | `ci-host-a-guardrails` | 9 | 0 | `dafe9aa3efecd29cbd3b7063c6c4cc53ebfa6f0e0a0678c34e69dc82f0e69830` |
| [webhook-ssrf](https://github.com/TheArchitectit/agent-guardrails-template/actions/runs/46805438391/job/143202181248) | `ci-host-a-guardrails` | 1 | 20 | `38db540f934c002229381d9c3ff2217e95bb3bf58074a2e4fbd2937303d6e1aa` |
