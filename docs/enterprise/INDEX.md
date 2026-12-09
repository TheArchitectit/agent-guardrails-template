# Enterprise Transformation — Agent Guardrails Template

Overview
- Objective: Elevate the Agent Guardrails Template to an enterprise-grade platform with governance, security, accessibility, observability, and DX maturity suitable for large businesses.
- Cadence: 12 monthly major releases (V1.0.0 → V12.0.0), with optional minor patches as needed.
- Key pillars: Governance, Architecture, Security & Compliance, Accessibility, Observability, IaC, Data Governance, Migration/Upgrade, Documentation as Code, DX.

How to use this index
- Review the Charter for scope and constraints.
- Consult the Governance Playbook for roles, ceremonies, and change-control processes.
- Use the Ownership Registry to map docs to owners and cadences.
- Review Tech Stack for tooling, licensing, and procurement posture.
- Consult the Release Calendar to track monthly DoDs, gates, and milestones.
- For each monthly sprint, read the DoD and acceptance criteria to ensure traceability to enterprise goals.

Governing principles
- Traceability: every change has an owner, a version, and an audit trail.
- Accessibility by default: WCAG 3.0+ conformance across all assets.
- Security by default: SBOMs, dependency governance, secrets management baked in from Day 1.
- Upgradability: clear upgrade paths, deprecation plans, migration tooling where feasible.
- Documentation as code: front matter, structured content, and CI gates for docs.

## Current evidence and readiness

The enterprise charter, governance playbook, ownership registry, release
calendar, and tech-stack inventory are planning artifacts. They do not by
themselves prove that the named boards, owners, release cadence, tools,
compliance mapping, support terms, or production controls are established.
Use the [current business-readiness gap analysis](business-readiness-gap-analysis.md)
for source-pinned implementation status, open evidence, owners, and a
qualification sequence. Its companion
[OpenSpec change](../../openspec/changes/archive/2026-12-09-assess-business-readiness/proposal.md)
defines the record and acceptance criteria.

For the next bounded engineering pickup, use the
[synthetic credential revocation boundary task](../handoffs/mcp-revocation-boundary-2026-12-05.md).
It produces local MCP evidence only; the integrated Codex outcomes and any
adopter acceptance remain separate.

Next steps
- Review and approve the governance artifacts (Charter, Governance Playbook).
- Populate the Ownership Registry with core docs and scale outward.
- Kick off the 12-month plan with monthly DoD gates and a CI-driven doc QA loop.

Note: This index points to the enterprise namespace files in docs/enterprise and to supporting templates in docs/templates and docs/sprints. Use the Quick Navigation and the toc to navigate between sections.
