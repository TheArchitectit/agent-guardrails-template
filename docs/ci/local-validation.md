# Local CI validation

Run the repository's declared Python and Go test/build commands and their
discovery gates from a local checkout:

```bash
scripts/run_local_ci.sh
```

The command reads `.guardrails/python-test-floor.json` and
`.guardrails/test-floor.json`, runs every listed test and build command, and
enforces each positive test floor. It also runs the deterministic Regression
Guard checks and their self-tests, plus the approved AIGGP charset gate and
self-test at commit `e2bca085d44a5e2b45cae68745f8ce9390388781`. The AIGGP source
must already be checked out cleanly in the ignored `.devgate/` directory at
that exact commit. The command does not clone it or install anything.

Prerequisites must already be available: Python 3, `pytest`, `pytest-cov`,
PyYAML, Go, a C compiler for the Go race suite, Git, `jq`, the Docker CLI,
the VS Code extension's locked devDependencies for the root suite's linting
control (`(cd ide/vscode-extension && npm ci --no-audit --no-fund)`), and
`govulncheck` v1.10.0. The Team Validation parity job installs each suite's
declared `setup_command` from `.guardrails/python-test-floor.json` before it
runs this command, so the locked extension toolchain is present there. The
parity and trusted-main jobs provision Node 20 with `actions/setup-node`
before those setup commands run, so the prerequisite does not depend on the
runner-bundled npm shim a shared pool lane happens to ship.
Install the pinned scanner with
`GOTOOLCHAIN=local go install golang.org/x/vuln/cmd/govulncheck@v1.10.0`. A missing prerequisite is reported before the checks
start. Use a Go toolchain that satisfies the module declarations. Go may download
the required toolchain or modules according to the local Go configuration.
Local Go tests use a 60-minute per-test timeout to allow for slower machines
and the burst load of the shared runner pool.

Python coverage is produced as `coverage.xml` in the checkout and validated
for a non-empty report. The local command does not upload it. The
Docker CLI transport test runs without a daemon. The Docker/Podman
engine-backed integration test is skipped by default. To opt in, set
`MCP_DOCKER_CONTEXT_ENGINE=docker` or `MCP_DOCKER_CONTEXT_ENGINE=podman`; the
workflow-compatible `MCP_DOCKER_CONTEXT_DAEMON=available` selects Docker. An
opt-in requires the selected engine and daemon to be available. The command
only checks engine availability; the test owns any temporary resources it
creates. No engine command runs by default.

## Named security checks

From the repository root, run the same 29 security checks that Team Validation
runs as individual jobs. The local command reads the job steps from the
checked-out workflow, including the exact Go packages, test filters and CLI
checks. It requires Bash, Git, Python 3 with PyYAML, and the Go toolchain
declared in `mcp-server/go.mod`. Allow space for the Go caches and temporary
test fixtures.

```bash
python3 scripts/run_local_security_matrix.py --list
python3 scripts/run_local_security_matrix.py
python3 scripts/run_local_security_matrix.py security-matrix-credential-issuance
```

The first command lists the job IDs. The second runs the full matrix. The last
runs one named job. Each row has its own start and result in the log. Save the
output and the checkout SHA when comparing runs.

## Event and image checks

Use [local event gates](local-event-gates.md) with an explicit push or pull
request commit range to run the event-scoped secret and lint checks locally.
Neither command creates GitHub comments or artifacts, or attests a remote runner.
The Team Validation parity job invokes these same entry points on its selected
runner; manual dispatch has no event range, so its event gate is explicitly
skipped. See the [workflow guide](workflows.md) for job and runner details.
The [task 1.4b parity record](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/task-1.4b-parity-evidence.md)
contains exact-SHA local, GitHub-hosted, and self-hosted-runner results, including scanner
and documentation advisory findings. It records direct `regression_check.py`
output, which is outside both canonical local wrappers.
The current suite verifies Docker build-context transport; it does not build
the production MCP image or prove a Codex connection. The associated work and
evidence are tracked in the [OpenSpec change](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/proposal.md).
The [real-image qualification](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-02-owner-push.md) records the separate rootless local build, hosted build, and self-hosted-runner submission to the isolated worker host.

To exercise an already-running, disposable MCP server through a real Codex
client, forward its test endpoint to loopback and run
`scripts/codex_mcp_runtime_smoke.sh` with a synthetic `GUARDRAILS_SMOKE_MCP_KEY`
in the environment. The installed Codex CLI needs its own model authorization.
The script enables only the read-only advisor-list tool in a temporary Codex
configuration and checks the actual tool result. It does not build the image,
start the server, configure a service, or provide unattended per-build testing.
Run this model-backed check only on demand; unattended builds should use
deterministic image/protocol checks and spend no model tokens.

`scripts/run_mcp_image_codex_harness.sh --receipt /path/outside/repo/receipt.txt`
is a rootless Podman image-and-protocol harness. It builds the
production Dockerfile, starts uniquely named disposable dependencies, and
checks MCP initialization, enumeration and a read-only call. The default does
not invoke a model. A candidate run on the worker host is recorded in the
[OpenSpec evidence](../../openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence.md).
The public per-build workflow delegates this acceptance to the isolated worker;
the local harness remains a separate operator-run path. Use it only on an
isolated authorized test host, never in an untrusted pull request with private
host access.
