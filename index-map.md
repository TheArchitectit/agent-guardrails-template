# Index Map

Find documentation by keyword. Each entry links to the file that covers it.
For a flat file listing, see [toc.md](toc.md); for an overview, start at the
[README](README.md).

## Getting started

| Keyword | Document |
|---------|----------|
| setup, install, quick start | [getting-started/quick-setup.md](docs/getting-started/quick-setup.md) |
| apply, existing repo, adopt | [getting-started/how-to-apply.md](docs/getting-started/how-to-apply.md) |
| submodule, embed, vendored, consume | [getting-started/submodule-and-consumer-wiring.md](docs/getting-started/submodule-and-consumer-wiring.md) |
| four laws, guardrails, forbidden, halt | [getting-started/agent-guardrails.md](docs/getting-started/agent-guardrails.md) |

## Architecture & design

| Keyword | Document |
|---------|----------|
| architecture, layers, data flow, deployment topology | [architecture/system-architecture.md](docs/architecture/system-architecture.md) |
| halt conditions, schema, design | [designs/halt-conditions-design.md](docs/designs/halt-conditions-design.md) |

## MCP server

| Keyword | Document |
|---------|----------|
| tools, mcp tools, validation, 37 core tools | [mcp-server/tools-reference.md](docs/mcp-server/tools-reference.md) |
| api, endpoints, rest | [mcp-server/API.md](mcp-server/api.md) |
| migration, version upgrade, rollback | [mcp-server/version-migration.md](docs/mcp-server/version-migration.md) |
| python to go, team manager migration | [mcp-server/python-to-go-migration.md](docs/mcp-server/python-to-go-migration.md) |
| deployment, docker, podman, compose | [mcp-server/DEPLOYMENT_GUIDE.md](mcp-server/deployment-guide.md); [Windows laptop Compose pilot](docs/laptop-compose-pilot.md) |
| server readme, setup | [mcp-server/README.md](mcp-server/README.md) |

## Integrations

| Keyword | Document |
|---------|----------|
| integration overview, all IDEs | [integrations/agents-and-skills-setup.md](docs/integrations/agents-and-skills-setup.md) |
| claude code, skills, hooks | [integrations/claude-code.md](docs/integrations/claude-code.md) |
| opencode, agents, jsonc | [integrations/opencode.md](docs/integrations/opencode.md) |
| cursor, rules | [integrations/cursor.md](docs/integrations/cursor.md) |
| windsurf | [integrations/windsurf.md](docs/integrations/windsurf.md) |
| copilot, github | [integrations/copilot.md](docs/integrations/copilot.md) |

## Teams

| Keyword | Document |
|---------|----------|
| team structure, roles, phases | [teams/team-structure.md](docs/teams/team-structure.md) |
| team tools, mcp team tools | [teams/team-tools.md](docs/teams/team-tools.md) |
| phase gates | [teams/team-tools-phase-gates.md](docs/teams/team-tools-phase-gates.md) |
| agent team mapping | [teams/team-tools-agent-mapping.md](docs/teams/team-tools-agent-mapping.md) |
| team errors, TEAM-001 | [teams/team-tools-errors.md](docs/teams/team-tools-errors.md) |

## Rules

| Keyword | Document |
|---------|----------|
| write rules, regex, patterns, prevention | [rules/writing-rules.md](docs/rules/writing-rules.md) |
| extract rules, parser, sync, database | [rules/extracting-rules.md](docs/rules/extracting-rules.md) |

## Standards

See [standards/INDEX.md](docs/standards/INDEX.md) — prompting, logging,
testing, infrastructure, documentation, dependency governance, and more.

## Workflows

See [workflows/INDEX.md](docs/workflows/INDEX.md) — execution, review,
commits, pushes, rollback, regression prevention, escalation.

## Security

| Keyword | Document |
|---------|----------|
| security audit, api audit | [security/security-audit-api.md](docs/security/security-audit-api.md) |
| security audit, code | [security/security-audit-code.md](docs/security/security-audit-code.md) |
| security audit, config | [security/security-audit-config.md](docs/security/security-audit-config.md) |
| security audit, containers | [security/security-audit-containers.md](docs/security/security-audit-containers.md) |
| security audit, database | [security/security-audit-database.md](docs/security/security-audit-database.md) |
| security audit, dependencies | [security/security-audit-dependencies.md](docs/security/security-audit-dependencies.md) |

## Advisors

See [advisors/INDEX.md](docs/advisors/INDEX.md) — cost, privacy, resilience.

## Domain guides

| Keyword | Document |
|---------|----------|
| ui, ux, components, design tokens | [ui-ux/ui-ux-standard.md](docs/ui-ux/ui-ux-standard.md) |
| accessibility, wcag | [accessibility/accessibility-guide.md](docs/accessibility/accessibility-guide.md) |
| spatial, xr, vr, ar | [spatial/spatial-computing-ui.md](docs/spatial/spatial-computing-ui.md) |
| ethical, dark patterns | [ethical/ethical-engagement.md](docs/ethical/ethical-engagement.md) |
| ai dev, vibe coding | [ai-dev/ai-assisted-dev.md](docs/ai-dev/ai-assisted-dev.md) |
| state management | [state/state-management.md](docs/state/state-management.md) |
| generative assets, c2pa | [generative/generative-asset-safety.md](docs/generative/generative-asset-safety.md) |
| monetization, iap, loot boxes | [monetization/monetization-guardrails.md](docs/monetization/monetization-guardrails.md) |
| multiplayer, chat moderation | [multiplayer/multiplayer-safety.md](docs/multiplayer/multiplayer-safety.md) |
| analytics, consent, a/b testing | [analytics/analytics-ethics.md](docs/analytics/analytics-ethics.md) |
| deployment, cross-platform, app store | [deployment/cross-platform-deployment.md](docs/deployment/cross-platform-deployment.md) |

## Platform baseline

| Keyword | Document |
|---------|----------|
| current platform, architecture, runtime, what's actually wired | [platform-current-state.md](docs/platform-current-state.md) |

## Operations

| Keyword | Document |
|---------|----------|
| troubleshooting, errors, debugging | [troubleshooting.md](docs/troubleshooting.md) |
| status, project status | [status.md](docs/status.md) |
| contributing, development | [CONTRIBUTING.md](CONTRIBUTING.md) |
| changelog, releases | [CHANGELOG.md](CHANGELOG.md) |

## Enterprise

See [enterprise/INDEX.md](docs/enterprise/INDEX.md) — charter, governance,
ownership, release calendar, tech stack.

| Keyword | Document |
|---------|----------|
| business readiness, production readiness, adoption gaps, enterprise evidence | [Business readiness gap analysis](docs/enterprise/business-readiness-gap-analysis.md) |
| successor task, synthetic credential revocation boundary | [Bounded local MCP revocation task](docs/handoffs/mcp-revocation-boundary-2026-12-05.md) |
| Codex MCP first sprint, internal lab profile, local image preflight | [2026-12-05 local lab evidence](openspec/changes/archive/2026-12-09-qualify-ci-environment-and-mcp-client/evidence-2026-12-05-local-lab.md) |

## Specs (Guardrail Gaps 2026)

See [specs/INDEX.md](docs/specs/INDEX.md) — design specs and change
proposals, including the OpenSpecs closing identified gaps vs 2026 AI
safety guardrail systems.

| Keyword | Document |
|---------|----------|
| OpenSpec catalog, canonical spec paths, status evidence | [OpenSpec index](openspec/INDEX.md) |
| spec status, spec vs shipped, what actually shipped | [specs/guardrail-gaps-2026/STATUS.md](docs/specs/guardrail-gaps-2026/STATUS.md) |
| prompt injection, injection defense, LLM security | [specs/guardrail-gaps-2026/01-prompt-injection-defense.md](docs/specs/guardrail-gaps-2026/01-prompt-injection-defense.md) |
| content filtering, semantic safety, llama guard, moderation | [specs/guardrail-gaps-2026/02-semantic-content-filtering.md](docs/specs/guardrail-gaps-2026/02-semantic-content-filtering.md) |
| sandbox, runtime isolation, containers, namespaces | [specs/guardrail-gaps-2026/03-runtime-sandbox-isolation.md](docs/specs/guardrail-gaps-2026/03-runtime-sandbox-isolation.md) |
| multi-agent, agent validation, safety chains | [specs/guardrail-gaps-2026/04-multi-agent-safety-policies.md](docs/specs/guardrail-gaps-2026/04-multi-agent-safety-policies.md) |
| indirect injection, file injection, provenance | [specs/guardrail-gaps-2026/05-indirect-prompt-injection.md](docs/specs/guardrail-gaps-2026/05-indirect-prompt-injection.md) |
| compliance, EU AI Act, NIST RMF, regulatory | [specs/guardrail-gaps-2026/06-regulatory-compliance-mapping.md](docs/specs/guardrail-gaps-2026/06-regulatory-compliance-mapping.md) |
| mcp endpoint auth, bearer, 401, /mcp authentication | [specs/AUTH-01-mcp-endpoint-auth.md](docs/specs/AUTH-01-mcp-endpoint-auth.md) |
| authorization, RBAC, roles, scoped API keys, permissions | [specs/11-authorization-scopes-and-roles.md](docs/specs/11-authorization-scopes-and-roles.md) |
| policy packs, policy lock, overlays, trust boundary | [specs/07-versioned-policy-pack-governance.md](docs/specs/07-versioned-policy-pack-governance.md) |
| control plane, component composition, evidence bundle, replay | [specs/08-control-plane-composition-and-evidence.md](docs/specs/08-control-plane-composition-and-evidence.md) |
| product roadmap, implementation phases, system exit gates | [specs/09-system-roadmap-and-phase-gates.md](docs/specs/09-system-roadmap-and-phase-gates.md) |
| FastMCP parity, MCP prompts, resources, progress, protocol tests | [specs/10-mcp-protocol-and-fastmcp-parity.md](docs/specs/10-mcp-protocol-and-fastmcp-parity.md) |
| public routes, CORS origins, trusted proxy, exposure profiles, bind address | [specs/12-web-exposure-boundary.md](docs/specs/12-web-exposure-boundary.md) |
| webhook SSRF, DNS rebinding, pinned resolution, redirects, safe egress | [specs/13-webhook-ssrf-hardening.md](docs/specs/13-webhook-ssrf-hardening.md) |
| optional OAP checker, host context, guardrail evidence, no effect authority | [specs/14-optional-oap-guardrail-checker/spec.md](docs/specs/14-optional-oap-guardrail-checker/spec.md) |
| cross-product auth, key ID, detached signature, trust roots, replay, both sides | [specs/15-secure-cross-product-method/spec.md](docs/specs/15-secure-cross-product-method/spec.md) |
| auth remediation, scope enforcement, config secrecy, lifecycle, Phase 0 release gates | [specs/16-authentication-authorization-and-evidence-remediation.md](docs/specs/16-authentication-authorization-and-evidence-remediation.md) |
| deployment TLS, profiles, secret sources, provider credentials | [specs/17-deployment-tls-and-secret-boundary.md](docs/specs/17-deployment-tls-and-secret-boundary.md) |
| migrations, startup, readiness, liveness, dependency state | [specs/18-migration-startup-and-readiness.md](docs/specs/18-migration-startup-and-readiness.md) |
| blocking CI, same commit, self-hosted runner isolation, negative controls, test floors | [specs/19-phase0-ci-security-gates.md](docs/specs/19-phase0-ci-security-gates.md) |
| sprint A0, registry fail-closed, config secrecy, argument privacy | [sprints/SPRINT-A0-registry-fail-closed-and-config-secrecy.md](docs/sprints/SPRINT-A0-registry-fail-closed-and-config-secrecy.md) |
| sprint A1, principal authorization, scope/role/resource intersection | [sprints/SPRINT-A1-principal-authorization.md](docs/sprints/SPRINT-A1-principal-authorization.md) |
| sprint A2, credential lifecycle, secret source, least privilege | [sprints/SPRINT-A2-credential-lifecycle.md](docs/sprints/SPRINT-A2-credential-lifecycle.md) |
| sprint A3, deployment TLS, migration readiness | [sprints/SPRINT-A3-deployment-readiness.md](docs/sprints/SPRINT-A3-deployment-readiness.md) |
| sprint A4, CI security gates, mutation-kill, provenance | [sprints/SPRINT-A4-ci-security-gates.md](docs/sprints/SPRINT-A4-ci-security-gates.md) |
| remediation, auth audit, legacy fallback, scope enforcement, config secrets, secret scan, release gates | [specs/16-authentication-authorization-and-evidence-remediation.md](docs/specs/16-authentication-authorization-and-evidence-remediation.md) |

## Reboot

See [reboot/INDEX.md](docs/reboot/INDEX.md) — planning material for the
Go-server rewrite: site design, story narrative (draft), feature breakdown,
star roadmap, and the F001–F100 change files.

## Releases and archive

See [releases/INDEX.md](docs/releases/INDEX.md) for release notes and
[archive/INDEX.md](docs/archive/INDEX.md) for historical sprints, plans and
reviews. Neither is maintained; see the navigation maps above for current
documentation.

## Archive

Historical docs (past sprints, reviews, plans) live in
[docs/archive/](docs/archive/) — not maintained, kept for reference.
