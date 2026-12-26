# spec: PRODUCTION-DEPLOYMENT-PROCEDURE-01, PLATFORM-STATE-EVIDENCE-01, NUMBERED-DESIGN-STATUS-EVIDENCE-01, LOCAL-DRAFT-CI-EVIDENCE-01, DEVGATE-PIN-OWNERSHIP-01, DEVGATE-PIN-OWNERSHIP-02, PI-MCP-SDK-DEVELOPMENT-01
"""The state/guide/record and manifest controls.

Procedure Sec. 4:
  * the deployment guide and the platform inventory are DOC-DELIVERABLES — the
    document is the product, so the control asserts the document keeps the
    controls and the bounds it claims;
  * the numbered-design reconciliation, the local-draft evidence and the pin
    ownership are RECORD-DELIVERABLES — the record is the product, so the
    control asserts the record keeps its dates, sources, measured fields and
    stated limits;
  * the Pi SDK declaration is a manifest contract: development-only, exact
    version, locked, never a production dependency.
"""
from __future__ import annotations

import json
import re
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
GUIDE = REPO / "mcp-server" / "deployment-guide.md"
PLATFORM = REPO / "docs" / "platform-current-state.md"
NUMBERED = (REPO / "openspec" / "changes" / "archive"
            / "2026-11-26-legacy01-stale-numbered-design-claims" / "evidence.md")
DRAFT = (REPO / "openspec" / "changes" / "archive"
         / "2026-11-25-verify-draft-workflows-locally" / "evidence.md")
PIN = (REPO / "openspec" / "changes" / "archive"
       / "2026-12-09-reconcile-devgate-pin-ownership" / "evidence"
       / "pin-ownership-2026-12-09.md")
PI_MANIFEST = REPO / "pi-extension" / "package.json"
PI_LOCK = REPO / "pi-extension" / "package-lock.json"
PIN_VALUE = "8ccb4467c70614c37f4a533428d2aa1e09a80517"


def flat(path: Path) -> str:
    assert path.is_file(), f"the deliverable is missing: {path}"
    return re.sub(r"\s+", " ", path.read_text(encoding="utf-8"))


def test_deployment_guide_states_the_current_controls_and_superseded_paths():
    """PRODUCTION-DEPLOYMENT-PROCEDURE-01 -- one current procedure."""
    text = flat(GUIDE)
    assert "PRODUCTION-DEPLOYMENT-PROCEDURE-01" in text, \
        "the guide does not name its requirement"
    for control in ("DEPLOYMENT_PROFILE", "Preflight", "migration", "readiness",
                    "recovery"):
        assert control.lower() in text.lower(), \
            f"the guide omits the {control!r} control"
    assert "superseded" in text.lower(), \
        "the guide does not identify superseded paths"
    assert "Protected secret" in text or "secret" in text.lower(), \
        "the guide omits protected secret sourcing"
    assert "staging" in text.lower(), "the guide omits the staging step"
    assert "The current production procedure" in text, \
        "the guide carries no current-procedure section"


def test_platform_inventory_bounds_the_audit_store_claim():
    """PLATFORM-STATE-EVIDENCE-01 -- wiring fact, not durability claim."""
    text = flat(PLATFORM)
    assert "NewAuditStore" in text and "main.go" in text, \
        "the inventory does not cite the inspected audit-store attachment"
    assert "Operational durability" in text, \
        "the inventory does not separate durability from the wiring fact"
    assert "require integration evidence" in text, \
        "the inventory does not state what remains unproven"
    assert "every" not in text.lower().split("state and persistence", 1)[1][:800] or \
        "not claim" in text.lower(), \
        "the persistence section claims universal coverage"


def test_numbered_design_reconciliation_keeps_dates_sources_and_residuals():
    """NUMBERED-DESIGN-STATUS-EVIDENCE-01 -- the claim stays reviewable."""
    text = flat(NUMBERED)
    assert re.search(r"Reviewed base:\**\s*`[0-9a-f]{7,40}`", text), \
        "the reconciliation does not record its reviewed base"
    assert "Current source/test evidence and residual" in text, \
        "the reconciliation table names no evidence column"
    assert "remain open" in text or "remains open" in text, \
        "the residual requirement scope is not stated"
    assert re.search(r"2026-\d\d-\d\d", text), "no historical date is retained"
    assert "does not close" in text or "does not alter" in text, \
        "the record does not bound what the reconciliation established"


def test_local_draft_record_carries_base_head_jobs_toolchain_and_result():
    """LOCAL-DRAFT-CI-EVIDENCE-01 -- a local draft check is a record."""
    text = flat(DRAFT)
    assert re.search(r"`[0-9a-f]{40}`", text), "the record names no full revision"
    assert "base" in text.lower() and "head" in text.lower(), \
        "the record does not bind the base and head"
    for workflow in ("Regression Guard", "Documentation Standards Check",
                     "Guardrails Compliance Check", "Secret Validation",
                     "Team Validation"):
        assert workflow in text, f"the record omits the {workflow!r} job"
    assert "Python 3." in text, "the record names no toolchain"
    assert "passed" in text.lower(), "the record states no result"


def test_pin_ownership_record_binds_the_pin_and_the_clean_fetch():
    """DEVGATE-PIN-OWNERSHIP-01/02 -- the pin record is the product."""
    text = flat(PIN)
    assert "DEVGATE-PIN-OWNERSHIP-01" in text and "DEVGATE-PIN-OWNERSHIP-02" in text, \
        "the record does not name both requirements"
    assert PIN_VALUE in text, "the selected immutable pin is not recorded"
    assert re.search(r"git fetch|fetched", text), \
        "the record does not show an authorized fetch"
    assert "branch-only" in text, \
        "the branch-only lineage is not distinguished from the template pin"
    assert "abc8c730e066a3377d4cac83d6605d249c6bf5b2" in text, \
        "the import snapshot commit is not recorded"
    assert "private repository topology" in text, \
        "the record does not say it withholds private repository topology"


def test_pi_sdk_is_a_locked_development_dependency_only():
    """PI-MCP-SDK-DEVELOPMENT-01 -- declared, locked, not production."""
    manifest = json.loads(PI_MANIFEST.read_text(encoding="utf-8"))
    dev = manifest.get("devDependencies", {})
    assert "@modelcontextprotocol/sdk" in dev, \
        "the MCP SDK is not a development dependency"
    assert "@modelcontextprotocol/sdk" not in manifest.get("dependencies", {}), \
        "the MCP SDK is a production dependency, so standalone use would need it"
    assert re.fullmatch(r"\d+\.\d+\.\d+", dev["@modelcontextprotocol/sdk"]), \
        "the development dependency is a range, not a locked version"
    lock = json.loads(PI_LOCK.read_text(encoding="utf-8"))
    packages = lock.get("packages", {})
    assert "node_modules/@modelcontextprotocol/sdk" in packages, \
        "the lockfile does not pin the MCP SDK"
    assert packages["node_modules/@modelcontextprotocol/sdk"].get("dev") is True, \
        "the lockfile does not mark the SDK as development-only"
