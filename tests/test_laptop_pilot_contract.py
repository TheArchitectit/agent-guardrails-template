# spec: LOCAL-DOCKER-COMPOSE-PILOT-01, LOCAL-DOCKER-COMPOSE-PILOT-04, LOCAL-DOCKER-COMPOSE-PILOT-05, LOCAL-DOCKER-COMPOSE-PILOT-06
"""The laptop pilot's Compose/launcher contract.

The pilot's deliverable for these four requirements is the Compose file plus the
launcher's teardown line, so the control parses the shipped artifacts and
asserts the structure the requirements name. It fails when the build context,
the loopback publishes, the startup dependency conditions, or the retained
volumes change.

WEAK-BY-CLASS CALLOUT: this is a structural contract over the artifacts, not a
live stack run. The Windows-only launcher behaviors (preflight, env generation,
repin, render/readiness) are not exercised here and are recorded as WIRED with
their host blocker in the spec's closure table.
"""
from __future__ import annotations

import re
from pathlib import Path

import yaml

REPO = Path(__file__).resolve().parent.parent
COMPOSE = REPO / "docker-compose.yml"
LAUNCHER = REPO / "scripts" / "start-laptop-pilot.ps1"


def compose() -> dict:
    return yaml.safe_load(COMPOSE.read_text(encoding="utf-8"))


def test_pilot_01_build_context_is_mcp_server_relative_to_the_root():
    """LOCAL-DOCKER-COMPOSE-PILOT-01 -- root-relative build context."""
    services = compose()["services"]
    for name in ("mcp-server", "migrate"):
        build = services[name]["build"]
        context = Path(build["context"])
        assert not context.is_absolute(), f"{name}: context must be root-relative"
        assert (REPO / context).is_dir(), f"{name}: context {context} does not exist"
        dockerfile = (REPO / context / build["dockerfile"])
        assert dockerfile.is_file(), (
            f"{name}: dockerfile resolves relative to {context}, "
            f"{build['dockerfile']} is missing")
    assert Path("mcp-server") == Path(services["mcp-server"]["build"]["context"])


def test_pilot_04_local_profile_attestation_and_loopback_only_publishes():
    """LOCAL-DOCKER-COMPOSE-PILOT-04 -- local profile, local bridge, loopback."""
    env = compose()["services"]["mcp-server"]["environment"]
    joined = " ".join(env)
    assert "DEPLOYMENT_PROFILE=${DEPLOYMENT_PROFILE:-local}" in joined, \
        "the pilot must default to the local deployment profile"
    assert "DEPLOYMENT_BIND_ATTESTATION=" in joined and \
        "isolated-local-bridge:host-loopback-publish" in joined, \
        "the isolated local bridge attestation is not declared"
    published = compose()["services"]["mcp-server"]["ports"]
    assert published, "the pilot publishes no port"
    for mapping in published:
        assert str(mapping).startswith("127.0.0.1:"), (
            f"published port {mapping!r} is not loopback-only")


def test_pilot_05_startup_waits_for_healthy_dependencies_and_readiness():
    """LOCAL-DOCKER-COMPOSE-PILOT-05 -- health-gated startup + readiness."""
    service = compose()["services"]["mcp-server"]
    depends = service["depends_on"]
    assert depends["postgres"]["condition"] == "service_healthy"
    assert depends["redis"]["condition"] == "service_healthy"
    assert depends["migrate"]["condition"] == "service_completed_successfully", \
        "migrations must complete before the application starts"
    for dependency in ("postgres", "redis"):
        assert compose()["services"][dependency].get("healthcheck"), \
            f"{dependency} declares no healthcheck"
    healthcheck = service.get("healthcheck")
    assert healthcheck, "the application declares no readiness check"
    assert "--health-check" in " ".join(healthcheck["test"]), \
        "the application readiness check is not wired"
    # The startup gate is the Compose dependency conditions, not the published
    # lifecycle readiness: dependencies carry their own healthchecks.
    assert "start_period" in healthcheck or "retries" in healthcheck


def test_pilot_06_teardown_retains_named_data_volumes():
    """LOCAL-DOCKER-COMPOSE-PILOT-06 -- down without deleting the volumes."""
    volumes = compose()["volumes"]
    assert "pg_data" in volumes and "redis_data" in volumes, \
        "the pilot's named data volumes are not declared"
    text = LAUNCHER.read_text(encoding="utf-8")
    stop_lines = [line for line in text.splitlines()
                  if re.search(r"Stop with:.*\bdown\b", line)]
    assert stop_lines, "the launcher prints no stop command"
    for line in stop_lines:
        command = line.split("Stop with:", 1)[1]
        assert not re.search(r"\bdown\b[^\n]*(?:-v\b|--volumes\b)", command), (
            f"the printed teardown deletes the named volumes: {line.strip()}")
    assert "volumes are retained for restart" in " ".join(text.split())
