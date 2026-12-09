# Releases

Release notes and testing guidance.

## Current line

| Version | Document | Notes |
|---------|----------|-------|
| v3.8.15 | [v3.8.15.md](v3.8.15.md) | Per-build MCP acceptance and OpenSpec qualification plans |
| v3.8.14 | [v3.8.14.md](v3.8.14.md) | Local CI gate parity |
| v3.8.13 | [v3.8.13.md](v3.8.13.md) | CI runner portability and local inventory-driven validation; release candidate |
| v3.8.12 | [v3.8.12.md](v3.8.12.md) | Integration and CI hardening |
| v3.8.7 | [v3.8.7.md](v3.8.7.md) | Secret scan no longer trips on its SARIF upload; release publisher works without `gh` |
| v3.8.6 | [v3.8.6.md](v3.8.6.md) | All CI on the CI-HOST-A fleet; per-job fork guard; R19-13 and its gate rewritten |
| v3.8.5 | [v3.8.5.md](v3.8.5.md) | Release Coverage sees merge commits; reports-only exemption diffs against HEAD^1 |
| v3.8.4 | [v3.8.4.md](v3.8.4.md) | PREVENT-SUB-001 blocks committed tooling submodules; embedding guide reconciled |
| v3.8.3 | [v3.8.3.md](v3.8.3.md) | Submodule embedding guide; PR-comment permissions; changelog de-duplication |
| v3.8.2 | [v3.8.2.md](v3.8.2.md) | OpenSpec archive of aiggp-03/04/05/06; scan scoping |
| v3.8.1 | [v3.8.1.md](v3.8.1.md) | Release workflows routed to a runner that exists |
| v3.8.0 | [v3.8.0.md](v3.8.0.md) | Evidence API, sandbox isolation, release automation |
| v3.7.1 | [v3.7.1.md](v3.7.1.md) | README rewrite; corrected the tool count to 37 |
| v3.7.0 | [v3.7.0.md](v3.7.0.md) | Six 2026 guardrail subsystems; L0–L2 sandbox |
| v3.5.0 | [v3.5.0.md](v3.5.0.md) | |
| v3.4.0 | [v3.4.0.md](v3.4.0.md) | |
| v3.3.0 | [v3.3.0.md](v3.3.0.md) | Stateless StreamableHTTP transport |
| v3.2.0 | [v3.2.0.md](v3.2.0.md) | |

## Historical

Older release notes live in [archive/](archive/): `RELEASE_v1.9.0` through
`RELEASE_v1.10.0`, plus `RELEASE_v2.9.0`. The manual testing procedures are
[archive/RELEASE_TESTERS.md](archive/RELEASE_TESTERS.md).

## Testing a release

[archive/RELEASE_TESTERS.md](archive/RELEASE_TESTERS.md) — manual test procedures.

## Note on historical accuracy

Release notes are a historical record and are **not** rewritten when later
code changes invalidate them. Counts such as "35 tools" in v3.3.0 and
v3.4.0 describe the server as it stood at that release. For the current
tool surface see
[../mcp-server/tools-reference.md](../mcp-server/tools-reference.md).

## JavaScript dependency advisory review

Before citing an audit as release evidence, complete this review:

- [ ] Run the repeatable procedure in [`scripts/audit-javascript-dev-dependencies.mjs`](../../scripts/audit-javascript-dev-dependencies.mjs) and retain its date, package-tree lock identity, and tool versions.
- [ ] Review both full and `--omit=dev` results in the [dated report](../../openspec/changes/archive/2026-12-09-audit-javascript-dev-dependencies/evidence/2026-11-25/audit.md).
- [ ] Record a dated maintainer disposition and owner for each package row before citing the audit.

The report's adjacent JSON files are the raw npm outputs. A zero `--omit=dev` result does not establish reachability, exploitability, or a release policy decision. No severity threshold or automatic release block is implied.
