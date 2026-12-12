# local-docker-compose-pilot Specification

Status: OPEN (the Windows launcher acceptance is host-gated — scoped
publication 2026-12-09 via the tpl43 delta; see the acceptance status below)

## Purpose

Defines the root Compose build contract and a safe, isolated Windows laptop workflow for piloting the local MCP stack with disposable credentials and data.

## Requirements

### Requirement: Root Compose resolves the MCP build from the module directory
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-01 -->
The root Compose file SHALL resolve the MCP image build context from `mcp-server` relative to the repository root and resolve its Dockerfile relative to that context.

#### Scenario: Compose configuration is evaluated from the repository root
- **GIVEN** the user is in the repository root
- **WHEN** the root Compose configuration is resolved
- **THEN** the MCP build context is `./mcp-server` and the Dockerfile path is `deploy/Dockerfile` within that context

### Requirement: Laptop pilot requires a ready local Docker environment
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-02 -->
The Windows laptop pilot instructions SHALL require Docker Desktop with the WSL 2 Linux container backend and a responsive Docker Engine before stack startup.

#### Scenario: Preflight runs before startup
- **GIVEN** a user is preparing the laptop pilot on Windows
- **WHEN** Docker CLI and Compose v2 preflight checks run
- **THEN** both client and server availability and a Compose v2 version are confirmed before any service is started

### Requirement: Pilot credentials stay synthetic and outside the build context
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-03 -->
The pilot SHALL generate disposable credentials without printing them, store them in a user-local env file outside the repository build context, and refuse to overwrite an existing env file.

#### Scenario: New private env file is created
- **GIVEN** the selected user-local env file does not exist
- **WHEN** the pilot credential generation step runs
- **THEN** it creates a UTF-8 file without a byte order mark outside the repository and emits no credential values

#### Scenario: Existing env file is preserved
- **GIVEN** the selected user-local env file already exists
- **WHEN** the credential generation step runs
- **THEN** it stops without changing that file or printing credentials

### Requirement: Local pilot network publications remain loopback-only
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-04 -->
The laptop pilot SHALL set the local deployment profile and isolated local bridge attestation and publish MCP and Web ports only on host loopback.

#### Scenario: Pilot stack starts with local-only host bindings
- **GIVEN** Compose starts the pilot with the generated env file
- **WHEN** the MCP service is created
- **THEN** its deployment profile is `local`, its local bridge attestation is explicit, and both host port publications bind to `127.0.0.1`

### Requirement: Application startup waits for healthy dependencies
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-05 -->
The laptop pilot SHALL start the MCP service only after PostgreSQL and Redis report healthy status and SHALL provide an application readiness check.

#### Scenario: Dependencies become ready before the application
- **GIVEN** PostgreSQL or Redis is still unhealthy
- **WHEN** Compose evaluates the MCP service startup dependency
- **THEN** the MCP service is not started until both dependencies are healthy

#### Scenario: Database migrations complete before the application starts
- **GIVEN** PostgreSQL is healthy but the pilot database is not at the schema version required by MCP
- **WHEN** Compose starts the pilot application
- **THEN** a one-shot job from the same versioned MCP image applies and verifies the checked-in migrations through the required schema version using a protected runtime environment source, and MCP starts only after successful completion

#### Scenario: Pilot services share the isolated application bridge
- **GIVEN** the root Compose pilot is rendered
- **WHEN** Compose creates PostgreSQL, Redis, the migration job, and MCP
- **THEN** all four services attach to the same explicitly declared `guardrails-net` bridge and host publications remain loopback-only

#### Scenario: Application readiness is checked
- **GIVEN** the services have started
- **WHEN** the pilot readiness check requests `http://127.0.0.1:8081/health/ready`
- **THEN** readiness succeeds only when the endpoint returns HTTP 200

#### Scenario: Startup dependency checks do not depend on published lifecycle readiness
- **GIVEN** all startup dependencies and required schema checks pass while the application lifecycle is `STARTING`
- **WHEN** the application evaluates whether it can transition to `READY`
- **THEN** it evaluates those dependency checks independently of the published readiness state, transitions to `READY`, and continues to require HTTP 200 for the readiness endpoint

### Requirement: Pilot teardown preserves named data volumes
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-06 -->
The default laptop pilot teardown SHALL stop and remove its containers and network without deleting named Postgres or Redis volumes.

#### Scenario: Default teardown retains disposable data
- **GIVEN** the laptop pilot is running with named data volumes
- **WHEN** the documented default teardown command runs
- **THEN** containers and network stop while both volumes remain available for a later restart

### Requirement: Standalone Windows launcher uses a pinned source archive
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-07 -->
The Windows pilot SHALL be runnable from a single PowerShell script without requiring Git or an existing repository checkout. It SHALL download the exact approved source revision, verify the expected archive SHA-256 before extraction, and install only the Compose project inputs under a user-local versioned directory.

#### Scenario: Standalone source bootstrap
- **GIVEN** the user has PowerShell, Docker Desktop, and network access to the official GitHub archive host but no repository checkout or Git installation
- **WHEN** the standalone launcher runs
- **THEN** it downloads the archive for revision `2d71e714ae06a6a7b639cf16bd388b6736143104`, verifies SHA-256 `cd7756d0e6baa84af622faa20a1f20cc0d180e8b1eb4df97a0dc1b75accc879f` before extraction, and installs the Compose file and MCP build context under `%LOCALAPPDATA%\GuardrailsLaptopPilot`

### Requirement: Windows launcher is repeatable without replacing pilot data
<!-- id: tpl-43-windows-cold-start -->
The launcher SHALL create its synthetic env file with create-new semantics, validate and reuse its own matching env file on restart, and preserve all pilot volumes. It SHALL reject unexpected ambient Compose overrides and containers with conflicting ownership labels. Cold-start and restart acceptance SHALL run only on a separate authorized Windows host or VM using the launcher's fixed project name, with no credential values recorded.

#### Scenario: Launcher reruns with its own pilot state
- **GIVEN** the versioned source and valid synthetic env file created by this launcher already exist
- **WHEN** the user runs the launcher again
- **THEN** it reuses the existing source and credentials, does not print secret values, and leaves named volumes available

#### Scenario: Existing credentials or containers are not owned by the launcher
- **GIVEN** the dedicated env file is malformed or a fixed-name container belongs to a different Compose project
- **WHEN** the launcher checks local pilot state
- **THEN** it stops without replacing credentials or taking over the container

#### Scenario: cold isolated first-run creates pilot state
- **GIVEN** the separate authorized host has the standard Docker Desktop process stopped, its configured local `desktop-linux` engine unavailable, and no launcher's fixed-name project containers, env file, or named volumes
- **WHEN** the user invokes the parameterless pinned launcher
- **THEN** it starts Docker Desktop, confirms the local Linux engine, creates synthetic credentials with create-new semantics without printing them, starts only the fixed-name isolated project, and records readiness and source revision without storing credential values

#### Scenario: isolated restart reuses credentials and data
- **GIVEN** the isolated cold first-run completed and its launcher-owned env file and named volumes exist
- **WHEN** the documented volume-preserving Compose teardown runs and the user invokes the same pinned launcher again without arguments
- **THEN** the launcher reuses the validated credentials, preserves named volumes, and records a redacted continuity result

#### Scenario: isolation or secret handling cannot be verified
- **GIVEN** the separate host is not authorized, fixed-name state already exists, or secret-safe comparison cannot be performed
- **WHEN** acceptance is prepared or executed
- **THEN** the acceptance run stops before modifying any existing pilot state and remains unverified

### Requirement: Windows launcher preserves credentials across source updates
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-09 -->
When source is repinned, the launcher SHALL validate the immediately prior revision's env file and create the new revision's env file with the same credentials using create-new semantics. It SHALL leave the prior env file unchanged.

#### Scenario: Source revision update preserves credentials for existing volumes
- **GIVEN** the prior pinned revision has a valid launcher-owned env file and its Compose project volumes exist
- **WHEN** the launcher starts from a newly pinned revision
- **THEN** it validates the prior file, creates the new revision's env file without overwriting either file, preserves all credential values, and uses the new source revision for the image build

### Requirement: Windows launcher does not replace credentials for existing data
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-10 -->
If project volumes exist without a valid current or immediately prior launcher env file, the launcher SHALL stop without generating new credentials or changing the volumes.

#### Scenario: Existing volumes without validated credentials fail closed
- **GIVEN** project volumes exist but no valid current or prior launcher env file is available
- **WHEN** the launcher prepares pilot credentials
- **THEN** it stops without generating new credentials or changing the volumes

### Requirement: Windows launcher targets only the local Docker Desktop Linux engine
<!-- id: tpl-43-windows-engine-startup -->
The launcher SHALL use an explicit `desktop-linux` context whose endpoint is Docker Desktop's local Windows Linux-engine named pipe, verify that the engine reports Linux, and start the installed Docker Desktop app when it is stopped. It SHALL NOT change Docker context or container mode. TPL-43 acceptance SHALL verify this behavior only on a separate authorized Windows host or VM.

#### Scenario: Docker Desktop is stopped
- **GIVEN** the `desktop-linux` context resolves to Docker Desktop's local Linux named pipe but the engine is not ready
- **WHEN** the launcher starts the pilot
- **THEN** it starts the standard Docker Desktop application and waits up to five minutes for the local Linux engine before Compose actions

#### Scenario: stopped Desktop process and unavailable local engine on acceptance host
- **GIVEN** a separate authorized Windows host or VM has the configured local `desktop-linux` context but Docker Desktop is stopped and the engine is unavailable
- **WHEN** the parameterless pinned launcher runs
- **THEN** it starts the standard Docker Desktop application, waits no more than five minutes, confirms the named-pipe endpoint resolves to a responsive Linux engine, and proceeds only against the launcher's fixed project name

#### Scenario: the selected engine is not the authorized local engine
- **GIVEN** the context endpoint or engine identity differs from the separate authorized host's local Docker Desktop Linux engine
- **WHEN** the launcher checks its target
- **THEN** it stops before running any Compose operation and the acceptance remains unverified

### Requirement: Launcher checks effective local policy before startup
<!-- id: LOCAL-DOCKER-COMPOSE-PILOT-12 -->
Before container startup the launcher SHALL render and inspect Compose configuration without revealing credentials, then verify source revision, local profile and attestation, credential wiring, and IPv4 loopback-only port publications. After startup it SHALL check the active port bindings and application readiness.

#### Scenario: Rendered configuration matches pilot policy
- **GIVEN** ambient variables cannot override the selected synthetic env file
- **WHEN** the launcher validates Compose configuration
- **THEN** it confirms the expected build revision, synthetic credential sources, local deployment profile, local bridge attestation, and ports 8080 and 8081 on `127.0.0.1` before `up`

#### Scenario: Started pilot is ready on loopback
- **GIVEN** Compose health-aware startup succeeds
- **WHEN** the launcher checks the active bindings and readiness endpoint
- **THEN** both services ports map to IPv4 loopback and `http://127.0.0.1:8081/health/ready` returns HTTP 200

## Acceptance status (scoped publication — 2026-12-09)

The four Windows launcher requirements (repeatable-without-replacing,
credentials-across-updates, no-credential-replacement, local-engine-only,
effective-policy-check) published via the tpl43 delta at its scoped archive.
The separate-host cold-start acceptance they require is **NOT_RUN —
host-gated**: no Windows host appears in the live fleet map (the
fleet-production-readiness audit's probe: CI-HOST-A, LAB-HOST-1-LAB-HOST-5, workstation-a,
nixos-plasma-down all Linux). The TPL-39 startup/restart evidence alone must
not close the acceptance (the tpl43 workflow follow-up). The named remainder:
a provisioned + authorized separate Windows host/VM (Docker Desktop, stopped
cold start, unavailable `desktop-linux` engine, clean fixed-name project
state); tasks 1.1-2.3 run as recorded in the tpl43 package evidence. **Owner:
Deployment/pilot QA maintainers (`TPL-43`)** — the fleet map has no Windows
host, so provisioning one is an ownership action, not agent work. No agent can
clear this cell by writing code: the launcher is already implemented, and what
is missing is the host it must run on.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `LOCAL-DOCKER-COMPOSE-PILOT-01` (Root Compose resolves the MCP build from the module directory) | **EXERCISED** | `docker-compose.yml` | `tests/test_laptop_pilot_contract.py` |
| `LOCAL-DOCKER-COMPOSE-PILOT-02` (Laptop pilot requires a ready local Docker environment) | **WIRED** | `scripts/start-laptop-pilot.ps1` | the launcher's preflight requires Docker Desktop on the WSL 2 backend and a responsive engine; no PowerShell/Windows host runs it here, so the preflight is NOT_RUN (host-gated). Clears with: a provisioned, authorized Windows host/VM carrying Docker Desktop + the WSL 2 engine and PowerShell, on which the preflight runs against a clean fixed-name project state. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `LOCAL-DOCKER-COMPOSE-PILOT-03` (Pilot credentials stay synthetic and outside the build context) | **WIRED** | `scripts/start-laptop-pilot.ps1` | the env-file generation (user-local path, no print, create-new) is implemented in the launcher and its PowerShell unit control does not run here (no PowerShell) — NOT_RUN, host-gated. Clears with: the same authorized Windows host running the launcher's PowerShell env-upgrade control (it needs PowerShell, not Docker). Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `LOCAL-DOCKER-COMPOSE-PILOT-04` (Local pilot network publications remain loopback-only) | **EXERCISED** | `docker-compose.yml` | `tests/test_laptop_pilot_contract.py` |
| `LOCAL-DOCKER-COMPOSE-PILOT-05` (Application startup waits for healthy dependencies) | **EXERCISED** | `docker-compose.yml` | `tests/test_laptop_pilot_contract.py` |
| `LOCAL-DOCKER-COMPOSE-PILOT-06` (Pilot teardown preserves named data volumes) | **EXERCISED** | `docker-compose.yml`, `scripts/start-laptop-pilot.ps1` | `tests/test_laptop_pilot_contract.py` |
| `LOCAL-DOCKER-COMPOSE-PILOT-07` (Standalone Windows launcher uses a pinned source archive) | **WIRED** | `scripts/start-laptop-pilot.ps1` | the standalone bootstrap downloads the pinned revision and checks the archive SHA-256 in the launcher; the download path is NOT_RUN here (no PowerShell and no approved network lane). Clears with: a Windows host with PowerShell and an approved network lane to the official GitHub archive host, running the parameterless launcher against a clean `%LOCALAPPDATA%` target. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `tpl-43-windows-cold-start` (Windows launcher is repeatable without replacing pilot data) | **WIRED** | `scripts/start-laptop-pilot.ps1` | host-gated: the cold-start acceptance needs an authorized Windows host the fleet does not have; the launcher's PowerShell unit control cannot run here — NOT_RUN. Clears with: the separate authorized Windows host/VM in the cold state the requirement names (Docker Desktop stopped, local `desktop-linux` engine unavailable, no launcher-owned state), running tpl43 tasks 1.1–2.3. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `LOCAL-DOCKER-COMPOSE-PILOT-09` (Windows launcher preserves credentials across source updates) | **WIRED** | `scripts/start-laptop-pilot.ps1` | the repin path reuses the prior revision's credentials with create-new semantics; its PowerShell unit control does not run here (no PowerShell) — NOT_RUN. Clears with: the authorized Windows host, two pinned revisions, and the launcher's PowerShell env-upgrade control run to green. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `LOCAL-DOCKER-COMPOSE-PILOT-10` (Windows launcher does not replace credentials for existing data) | **WIRED** | `scripts/start-laptop-pilot.ps1` | the fail-closed path for unvalidated volumes is implemented; it does not run here (no PowerShell) — NOT_RUN. Clears with: the authorized Windows host with launcher-owned volumes and no valid env file, running the launcher to its fail-closed branch. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `tpl-43-windows-engine-startup` (Windows launcher targets only the local Docker Desktop Linux engine) | **WIRED** | `scripts/start-laptop-pilot.ps1` | host-gated: the engine-startup acceptance needs an authorized Windows host and a selected local engine the fleet does not have — NOT_RUN. Clears with: the separate authorized Windows host with Docker Desktop stopped and the `desktop-linux` context resolving to its local named pipe, running the launcher's engine-startup path. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
| `LOCAL-DOCKER-COMPOSE-PILOT-12` (Launcher checks effective local policy before startup) | **WIRED** | `scripts/start-laptop-pilot.ps1` | the render-and-inspect preflight plus post-start readiness check is implemented; it does not run here (no PowerShell/Windows engine) — NOT_RUN. Clears with: the authorized Windows host with a working local engine, running the launcher's preflight and its post-start loopback/readiness check. Owner: Deployment/pilot QA maintainers (`TPL-43`). |
