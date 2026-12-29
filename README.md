<p align="center">
  <img src="docs/assets/banner.svg" alt="Agent Guardrails: checks, evidence and gates for software built with AI agents" width="100%">
</p>

# Agent Guardrails Template

[![Version](https://img.shields.io/badge/version-v3.8.30-blue.svg)](./CHANGELOG.md)
[![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-BSD--3--Clause-blue.svg)](./LICENSE)
[![Powered by Atlas Cloud](https://www.atlascloud.ai/oss-program/powered-by-atlas-cloud.svg)](https://www.atlascloud.ai/?ref=F6TYTG)
[![Sponsor](https://img.shields.io/badge/Sponsor-TheArchitectit-ea4aaa?logo=githubsponsors&logoColor=white)](https://github.com/sponsors/TheArchitectit)

**AI agents can write code, run commands and push branches. This project is about checking that work, and being honest about which checks can actually stop it.**

Agent Guardrails is a Go MCP/REST service plus the rules, policy packs and client wiring around it. An assistant can ask it whether a shell command, a git operation or a file edit breaks a rule before acting. It does **not** automatically intercept every action an AI host takes, and a client integration is not blocking unless a tested host hook or CI gate proves that behavior.

[What it gives you](#what-it-gives-you) | [How it works](#how-it-works) | [Try it](#advisory-client-setup) | [Status](#what-works-today) | [Humans and agents](#build-with-us-humans-and-agents) | [Sponsor](#sponsor)

## What it gives you

- **50 core `guardrail_*` MCP tools**, up to 72 with the optional modules, for command, git, file, scope, commit and halt-condition checks.
- **Engines behind the tools:** injection detection, content filtering, L0-L2 sandbox execution, provenance, multi-agent conflict resolution and compliance mapping, wired at different depths (see [status](#what-works-today)).
- **Plain-language agent rules:** the [Four Laws](skills/shared-prompts/four-laws.md), [halt conditions](skills/shared-prompts/halt-conditions.md) and [policy packs](policy-packs/).
- **Client material** for Copilot, IDEs and Pi, at mixed maturity.
- **A repository that gates itself:** OpenSpec specifications, a proof ledger, checksums and a 29-gate suite with a NOT_RUN monitor, so a check that did not run is never counted as a pass.

## How it works

<p align="center">
  <img src="docs/assets/architecture.svg" alt="An AI host asks the service over MCP or REST, the checks run, and a verdict comes back. Stopping an action takes a tested host hook or a CI gate." width="100%">
</p>

Every protection here sits at one of three levels, and we try not to blur them.

<p align="center">
  <img src="docs/assets/enforcement.svg" alt="Advisory: instructions an agent reads. Checked: a tool call gets a verdict. Blocking: only where a tested hook or CI gate proves it." width="100%">
</p>

## Run it from source

For source validation, use the exact Go version declared by `mcp-server/go.mod`
(`1.26.12` at this revision):

```sh
git clone https://github.com/TheArchitectit/agent-guardrails-template.git
cd agent-guardrails-template/mcp-server
go test ./...
go build ./cmd/server
```

Some tests require Linux facilities or configured services. Record skipped or environment-specific failures; do not call an incomplete local run green. Running the service requires PostgreSQL, Redis, credentials, and an explicit migration step. The root Compose file is a local-development starting point, not a production deployment: it contains placeholder DB/Redis fallbacks and the application listeners are HTTP paths. Review [deployment and TLS](docs/specs/17-deployment-tls-and-secret-boundary.md), [readiness and migrations](docs/specs/18-migration-startup-and-readiness.md), and [Phase 0 CI gates](docs/specs/19-phase0-ci-security-gates.md) before exposing it.

For the repository-wide local CI entry point, including the Python and Go
inventories and deterministic policy gates, see [local validation](docs/ci/local-validation.md).
Run `python3 scripts/run_local_security_matrix.py` for the 29 named Team Validation
security checks. Pass a job ID to run just that row. [Command and prerequisites](docs/ci/local-validation.md#named-security-checks)
## Advisory client setup

For Copilot-style advisory wiring into an existing project, from Bash or WSL:

```sh
bash scripts/guardrails-cli.sh init /path/to/project
bash scripts/guardrails-cli.sh doctor /path/to/project
```

This writes only the files recorded in the target project's manifest. `doctor` reports `UNKNOWN` when the local server is unavailable. The integration is advisory and does not block an agent. See [Copilot integration](integrations/copilot/README.md) and [how to apply the project](docs/getting-started/how-to-apply.md). For keeping this repo as a **local, untracked** tooling checkout instead of copying files, and why a committed submodule is now blocked ,  see [submodule embedding & consumer wiring](docs/getting-started/submodule-and-consumer-wiring.md).

## What works today

This is an active engineering repository, not yet a finished security product. The source-verified baseline is [`docs/platform-current-state.md`](docs/platform-current-state.md). It distinguishes what is wired and tested from what is conditional, library-only, proposed, or not yet connected to a production request path.

| Area | Current state | Do not infer |
|---|---|---|
| MCP and REST | Go service with bearer-protected `/mcp`, REST routes, health endpoints, web UI, and team tools such as `guardrail_team_health` | The server does not intercept actions an assistant never submits |
| Validation | Rule-based bash, file, and git validation tools are available | Tool availability is not host-level enforcement |
| Guardrail engines | Injection checks, streaming content filtering, L0-L2 sandbox execution, multi-agent conflict resolution, provenance tools, and compliance mapping are implemented at varying integration depths; optional classifier backends require configuration | Constructing L4 LLM self-check fails closed because it is not implemented; an engine or helper's existence is not automatic host-level enforcement |
| Sandbox isolation | Declared secret names are scrubbed from direct/namespace execution environments, selected variables can be forwarded to rootless L2, and the capability matrix includes state persistence | These mechanisms do not make every execution sandboxed; callers must select and configure a sandbox level |
| Cross-product evidence | Authenticated policy checks cover `POST /api/evidence/verify`, with trust-store and revocation-snapshot validation | Evidence verification never grants an OpenAgentPlatform effect; the OAP checker remains library-only, without an MCP or REST route |
| Provenance | Chain, ledger, and MCP tools are available; the engine uses the in-memory cache | Redis cache selection and system-prompt augmentation are library helpers without production wiring |
| Outbound webhooks | Webhook delivery enforces an SSRF policy at delivery time: non-public destinations, redirects, and private/loopback dial attempts are refused (`internal/notifications`, tested) | This covers the webhook dispatch path only; it is not a general egress firewall |
| Authorization | Credentials resolve to scoped principals; scope x role x resource intersection is enforced and tested on web REST and the MCP full path | Credential lifecycle/rotation and some decision-audit rows are not yet exercised end to end |
| Integrations | Copilot, IDE, Pi, and other client material exists at mixed maturity | Every client/server pair is not yet contract-tested |
| CI | Workflows default to GitHub-hosted Linux and accept an owner-configured `CI_RUNNER_LABELS` JSON array for self-hosted runners. The lab uses a repo-scoped self-hosted runner on `CI-HOST`; same-repository PRs run there behind a per-job fork guard, so fork PRs are skipped before runner assignment; trusted-main validation keeps its `refs/heads/main` guard; security-matrix jobs (fail-closed registry, MCP full-path authz, secret redaction, webhook SSRF, mutation-kill) on protected-branch pushes; Gitleaks secret validation with a reviewed baseline; pattern-based regression gates | Check the Actions tab for the current result. Green CI does not prove every runtime guardrail is wired; the full-history Gitleaks scan still exits 1 on real-looking findings that are deliberately not allowlisted pending rotation. The live consumer fork-event path remains unqualified. |

The tool registry contains a core set plus conditional tools. The registry maximum is not the live startup inventory; configuration and initialization determine what is actually exposed. See the [tool reference](docs/mcp-server/tools-reference.md) and [gap reconciliation](docs/specs/guardrail-gaps-2026/STATUS.md). Security-row status (WIRED / EXERCISED / NOT_EXERCISED / NOT_RUN) is reconciled against source per sprint in [docs/sprints/](docs/sprints/).

## Build with us: humans and agents

This repository is written to be worked on by people and coding agents together. The rules are the same for both: a claim needs evidence, and a skipped check is not a pass.

<p align="center">
  <img src="docs/assets/workflow.svg" alt="Specify, plan, build, prove, accept. A red gate sends the work back to be fixed and run again." width="100%">
</p>

| Step | If you are an agent | If you are a person |
|---|---|---|
| Start | Read [`CLAUDE.md`](CLAUDE.md), [`index-map.md`](index-map.md) and the [handoff](HANDOFF-agent-guardrails-template.md) | Read [CONTRIBUTING](CONTRIBUTING.md) and the [current baseline](docs/platform-current-state.md) |
| Pick work | Take a bounded item from the [sprint plans](docs/sprints/plans/README.md) | Choose priorities, or open an issue with the problem |
| Build | Stay in scope, read before editing, stop on a halt condition | Review behavior and wording, not only whether tests pass |
| Prove | Run the [local CI](docs/ci/local-validation.md) and record what did not run | Check that the evidence covers the claim |
| Accept | Never self-certify | The owner decides; production acceptance stays with the adopter |

One habit worth copying: a known failure is declared as debt with a named owner in [`.guardrails/openspec-gate-debt.json`](.guardrails/openspec-gate-debt.json). An undeclared failure fails the run, and the ratcheted entries may only shrink. See the [OpenSpec index](openspec/INDEX.md) for specification status.

Outside contributors: fork, branch and open a pull request as described in [CONTRIBUTING](CONTRIBUTING.md). Fork pull requests are skipped before a self-hosted runner is assigned.

## Product family and responsibility boundaries

This repository is one part of a broader, still-proposed security family:

```text
Agent Guardrails Template   agent/runtime checks, MCP/REST policy, evidence
           |
           | bounded, signed evidence; never effect authority
           v
AIGGP / DevGate             repository gates, coherence, CI evidence, runners
           |
           | optional organization-consumer contract
           v
Go OpenAgentPlatform        native tenant, grant, action and effect authority

Rust radicalopenmcpplatform is a separate MCP/plugin server with its own
transport, filesystem and plugin-trust boundary. It is not the Go OAP authority.
```

The products are not merged by implication. Cross-product evidence is proposed, must bind the exact subject/policy/evaluator context, and never authorizes an OAP effect by itself. See the [system roadmap](docs/specs/09-system-roadmap-and-phase-gates.md), [authorization contract](docs/specs/11-authorization-scopes-and-roles.md), and [cross-product method](docs/specs/15-secure-cross-product-method/spec.md).

## Repository layout

| Path | Purpose |
|---|---|
| [`mcp-server/`](mcp-server/) | Go MCP/REST service and validation components; separate Go module |
| [`cmd/team-cli/`](cmd/team-cli/) | Go frontend for the Python team manager; separate module |
| [`scripts/`](scripts/) | Setup, validation, and team-management utilities |
| [`integrations/`](integrations/) and [`pi-extension/`](pi-extension/) | Client and host integration material |
| [`policy-packs/`](policy-packs/) and [`.guardrails/`](.guardrails/) | Policy and prevention-rule inputs; consumers vary by subsystem |
| [`examples/`](examples/) | Illustrative language examples; verify commands before advertising support |
| [`site/`](site/) and [`web/`](web/) | Separate site and web UI surfaces |
| [`docs/`](docs/) | Onboarding, architecture, operations, specifications, audits, and history |

Documentation is intentionally categorized but not physically reorganized in this pass. Use [`index-map.md`](index-map.md) for keyword navigation and [`toc.md`](toc.md) for the complete inventory. Historical and proposed material is labeled; file presence is not implementation evidence.

## Documentation entry points

- [Current platform baseline](docs/platform-current-state.md)
- [Getting started](docs/getting-started/quick-setup.md)
- [Apply to an existing repository](docs/getting-started/how-to-apply.md)
- [MCP tool reference](docs/mcp-server/tools-reference.md)
- [Architecture](docs/architecture/system-architecture.md)
- [Roadmap and phase gates](docs/specs/09-system-roadmap-and-phase-gates.md)
- [Security policy](SECURITY.md)
- [Contributing](CONTRIBUTING.md)
- [Keyword index](index-map.md)
- [Complete file listing](toc.md)

## CI and evidence

For workflow triggers, runner selection, event-specific checks, GitHub-only
evidence, and the lab's signed per-build worker check, see [CI workflows
and local validation](docs/ci/workflows.md) and [per-build worker](docs/ci/guardrails-per-build-worker.md).
The [OpenSpec index](openspec/INDEX.md) lists the canonical specifications,
active proposals, archived changes, and audit records, including the proposed
[CI environment and MCP client qualification](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/proposal.md).
The [MCP image qualification](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-02-owner-push.md) records the three builds, the per-build worker host image audit, and the outstanding live consumer fork check.
The [task 1.4b parity record](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/task-1.4b-parity-evidence.md) records the completed reconciliation for source SHA `238107210fa7ddfc9770a27fa3e843674284e12d`, with separate GitHub-hosted, `CI-HOST`, and `host-5` evidence. That historical parity evidence does not claim the checks ran on the source revision identified by [`VERSION`](VERSION) and [`CHANGELOG.md`](CHANGELOG.md).
The [OpenSpec sprint plans](docs/sprints/plans/README.md) map specifications and
proposals to agent roles, coding-platform qualification, model guidance, and
estimated effort.

## CI runner selection

GitHub Actions defaults to `ubuntu-latest` when the repository variable
`CI_RUNNER_LABELS` is unset. To use an owner-managed runner, set that repository
variable to a JSON array of its GitHub Actions labels. For example,
`["self-hosted","Linux","X64","your-repo-runner"]` selects a Linux runner
with those labels. The Guardrails lab sets the final label to its registered
self-hosted runner label. An invalid array or unavailable runner leaves the jobs
failed or queued, so check the variable and runner registration if jobs do not
start. Only repository administrators can change the variable. Live fleet
topology belongs in the private infrastructure repository, not in this one.

Same-repository pull requests run on the selected runner. The existing fork
PR guard skips jobs before runner assignment, including when the hosted default
is selected. The R19-13 regression and offline foreign-head matrix evaluate
the guards for owner workflows; a live consumer fork event has not been run.
A self-hosted runner needs repository isolation, an isolated
workspace, and cleanup. The trusted-main job probes the actual checkout and
retains its isolation checks on either runner type. Coverage reports are
retained as GitHub Actions artifacts for seven days.

## Sponsor

Agent tooling is moving fast, and the checking side needs steady work: tested blocking hooks for more hosts, contract tests for every client, and qualification runs on real platforms. Those are the gaps listed above, in the open.

[**Sponsor on GitHub**](https://github.com/sponsors/TheArchitectit) to fund development, testing infrastructure and model/API costs. A bug report, a tested host hook or a fix to an overstated claim helps just as much.

## Atlas Cloud sponsorship

This project is sponsored by [Atlas Cloud for Open Source](https://www.atlascloud.ai/?ref=F6TYTG) ,  $50/month in credits across 300+ image, video, audio, 3D, and LLM models. AI-backed checks can route through Atlas instead of pay-per-use endpoints. See [Atlas Cloud setup](docs/integrations/atlas-cloud.md).

## Version and history

The product source version is recorded in [`VERSION`](VERSION). Release Coverage checks that the annotated version tag points to the exact product commit on `main` and that the changelog contains its release entry. The tag triggers publication. See the [release notes index](docs/releases/INDEX.md), [changelog](CHANGELOG.md) and [published releases](https://github.com/TheArchitectit/agent-guardrails-template/releases).

The v3.7.1 notes and tag belong to a separate historical development line; they are not an ancestor or diff base for the current v3.8 development line. Treat [`CHANGELOG.md`](CHANGELOG.md) and the source-verified baseline as complementary: release notes describe shipped changes, while the baseline distinguishes wired behavior from conditional, library-only, and proposed work.

## License and support

BSD-3-Clause, see [LICENSE](LICENSE). Report vulnerabilities as described in the [security policy](SECURITY.md).

Built by [TheArchitectit](https://github.com/TheArchitectit) with AI-assisted development.

| Service | Your Bonus | Details | Referral Code |
|---|---:|---|---|
| [**Neuralwatt**](https://portal.neuralwatt.com/auth/register?ref=NW-ROGER-ET3Y) | $5 in credits | Refer a friend; when they use $25 in compute, both earn $5 | `NW-ROGER-ET3Y` |
| [**Synthetic**](https://synthetic.new/?referral=UAWqkKQQLFkzMkY) | $10 in credits | Subscribe and both receive a $10 credit | `UAWqkKQQLFkzMkY` |
| [**Ozore**](https://ozore.com/?ref=cwe4kdx0) | 50% off first month | AI-ready cloud; use code `lundrog50` | `lundrog50` |

[![Buy Me a Coffee](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-TheArchitectit-FFDD00?style=for-the-badge&logo=buy-me-a-coffee&logoColor=black)](https://www.buymeacoffee.com/TheArchitectit)
