# mcp-session-topology Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Session state is process-local and the existing Kubernetes example requests two replicas. Adopters require a route and restart contract for each supported profile.

## Requirements

### Requirement: Deployment supports only validated MCP session topologies
<!-- id: MCP-SESSION-TOPOLOGY-01 -->
Deployment preflight SHALL verify that configured replicas and routing match the supported session mode. Session renewal or resumption after replacement SHALL retain principal and resource isolation using the documented contract.

#### Scenario: Unsupported configuration
- **WHEN** a profile declares incompatible replica count, session state or routing
- **THEN** preflight fails with the named conflict before deployment

#### Scenario: Supported session restart
- **WHEN** a client reconnects after a process or serving instance is replaced
- **THEN** a process-local profile requires a fresh initialization and a supported resumable profile verifies current authority and session identity before resuming

#### Scenario: Expired revoked or mismatched session
- **WHEN** a session is expired, the current credential has been revoked, or the authenticated principal differs from the session owner
- **THEN** no serving instance accepts the session or exposes its data to that caller

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/specs/mcp-session-topology/spec.md`](../../changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/specs/mcp-session-topology/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Deployment supports only validated MCP session topologies` | **EXERCISED** | Render/preflight topology validation (task 1.2) implemented in `scripts/render_k8s_profile.py` | Preflight scenario exercised 2026-12-04 (`python3 -m pytest -q tests/test_render_k8s_profile.py tests/regression/test_process_local_service_ports.py tests/regression/test_process_local_service_protocol.py` — 12 passed, 21 subtests; matches [Dec 1 receipt](../../changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/evidence/2026-12-01-process-local-preflight.md)). Restart/reinitialization/revocation/identity-drill scenarios RUN 2026-12-09 on lab-host-4 (the deployment drill: S1 restart → session-not-found → re-init; S2 identity separation — the legacy class read/validate vs the registry developer's Mutate; S3 in-place revocation → 401 within the 15s reload tick + expiry + the single-instance routing; image `sha256:4765d402…` from source `5c6c5d4` — see the [drill record](../../changes/archive/2026-12-09-tpl53-qualify-mcp-session-topology/evidence/deployment-drill-2026-12-09.md)) |
