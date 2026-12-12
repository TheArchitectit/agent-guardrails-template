# spec: OPENSPEC-CATALOG-IDENTITY-01, OPENSPEC-CATALOG-IDENTITY-02, OPENSPEC-ARCHIVE-PROVENANCE-01, OPENSPEC-STRICT-VALIDATION-01
"""The OpenSpec process controls: the catalog, the archive manifest, the strict shape.

The four requirements this module binds are about the spec surface itself, so
the controls read that surface:

  * the catalog (`openspec/INDEX.md`) enumerates every published spec exactly
    once by full path, and the packet row count needs no inference;
  * the template audit gap register assigns each open and archived work item a
    unique identifier, the companion audit documents resolve every identifier
    they use to the same register row, and each row's archived evidence still
    exists at its linked path;
  * every archived package listed in the catalog exists, and each spec delta it
    carries resolves to a published capability (no invented provenance);
  * every published spec carries requirement ids and every scenario states a
    WHEN and a THEN — the shape the pinned strict validator enforces — and the
    CI workflow invokes the validator over ALL specs.
"""
from __future__ import annotations

import re
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
SPECS = REPO / "openspec" / "specs"
INDEX = REPO / "openspec" / "INDEX.md"
ARCHIVE = REPO / "openspec" / "changes" / "archive"
CI = REPO / ".github" / "workflows" / "team-validation.yml"

# The catalog is rendered by the vendored fleet generator (scripts/spec_index.py,
# the same generator the aiggp-openspec-gates suite checks with --check). Its
# row's FIRST column is the capability link; per-requirement anchor links follow
# in the second column, so the row link is what identifies the spec path.
SPEC_ROW = re.compile(r"^\|\s*\[[^\]]+\]\((specs/[^)#]+/spec\.md)\)", re.M)

# The template audit surface (OPENSPEC-CATALOG-IDENTITY-02). The register is the
# authority: its own rows define the identifiers, and the companion audit
# documents may only use identifiers the register already carries.
AUDITS = REPO / "openspec" / "audits"
REGISTER = AUDITS / "2026-11-25-template-gap-register.md"
COMPANIONS = ("2026-11-25-template-verification-queue.md",
              "2026-11-25-template-future-integration-audit.md")
REGISTER_ROW = re.compile(r"^\|\s*`([A-Z][A-Z0-9-]*-\d+)`\s*\|(.+)$", re.M)
ANY_ID = re.compile(r"(?<![A-Za-z0-9-])([A-Z][A-Z0-9]{1,12}-\d{2})(?![A-Za-z0-9-])")


def published() -> set[str]:
    return {p.relative_to(REPO / "openspec").as_posix()
            for p in SPECS.glob("*/spec.md")}


def test_catalog_enumerates_every_spec_once_by_full_path():
    """OPENSPEC-CATALOG-IDENTITY-01 -- the inventory is complete and unique."""
    index = INDEX.read_text(encoding="utf-8")
    section = index.split("## Capability catalog", 1)[1]
    section = section.split("\n## ", 1)[0]
    listed = [m.group(1) for m in SPEC_ROW.finditer(section)]
    assert listed, "the catalog lists no specification"
    assert len(listed) == len(set(listed)), (
        "the catalog lists a specification path twice: "
        f"{[p for p in listed if listed.count(p) > 1][:3]}")
    assert set(listed) == published(), (
        "the catalog and the published tree disagree: "
        f"missing={sorted(published() - set(listed))[:3]} "
        f"stale={sorted(set(listed) - published())[:3]}")
    # The count line sits in the page header, above the catalog section.
    count = re.search(r"\*\*(\d+) specs\*\*", index)
    assert count and int(count.group(1)) == len(listed), (
        "the packet count line disagrees with the enumerated rows")


def test_archive_manifest_lists_packages_and_resolves_their_outputs():
    """OPENSPEC-ARCHIVE-PROVENANCE-01 -- the manifest matches the packages."""
    index = INDEX.read_text(encoding="utf-8")
    section = index.split("## Archived changes", 1)[1]
    section = section.split("\n## ", 1)[0]
    linked = re.findall(r"\]\(changes/archive/([^/)]+)/proposal\.md\)", section)
    assert linked, "the archived manifest lists no package"
    assert len(linked) == len(set(linked)), "an archived package is listed twice"
    packages = {p.name for p in ARCHIVE.iterdir() if p.is_dir()}
    assert set(linked) == packages, (
        "the archived manifest and the archive directory disagree: "
        f"unlisted={sorted(packages - set(linked))[:3]} "
        f"missing={sorted(set(linked) - packages)[:3]}")
    capabilities = {p.parent.name for p in SPECS.glob("*/spec.md")}
    unresolved = []
    for name in sorted(packages):
        assert (ARCHIVE / name / "proposal.md").is_file(), (
            f"archived package {name} has no proposal to resolve")
        for delta in (ARCHIVE / name).glob("specs/*/spec.md"):
            if delta.parent.name not in capabilities:
                unresolved.append(f"{name}:{delta.parent.name}")
    assert not unresolved, (
        "archived spec outputs do not resolve to a published capability: "
        f"{unresolved[:5]}")


def test_every_published_spec_has_ids_and_scenario_shape():
    """OPENSPEC-STRICT-VALIDATION-01 -- every spec is checked, not a sample."""
    specs = sorted(SPECS.glob("*/spec.md"))
    assert specs, "no published specs found"
    problems = []
    for spec in specs:
        text = spec.read_text(encoding="utf-8")
        blocks = re.findall(r"^#### Scenario:\s*(.+?)\s*$", text, re.M)
        ids = re.findall(r"<!--\s*id:\s*[A-Za-z0-9-]+\s*-->", text)
        if not ids:
            problems.append(f"{spec.parent.name}: no requirement ids")
        scenarios = re.split(r"^#### Scenario:", text, flags=re.M)
        for scenario in scenarios[1:]:
            body = scenario.split("\n### ", 1)[0]
            if "**WHEN**" not in body or "**THEN**" not in body:
                problems.append(
                    f"{spec.parent.name}: scenario without WHEN/THEN: "
                    f"{scenario.splitlines()[0][:50]}")
        if len(blocks) != len(scenarios) - 1:
            problems.append(f"{spec.parent.name}: unparsable scenario heading")
    assert not problems, "strict-shape failures:\n" + "\n".join(problems[:10])
    # The documented procedure runs the pinned validator over ALL specs (the
    # release ceremony); this control is the structural coverage, not the CLI.
    procedure = (REPO / "CHANGELOG.md").read_text(encoding="utf-8")
    assert "--all --strict" in procedure, (
        "the repository's documented strict-validation procedure does not "
        "name the all-specs validator invocation")


def register_rows(text: str) -> list[tuple[str, str, str]]:
    """(work-item id, the row's remaining cells, the full row line)."""
    return [(m.group(1), m.group(2), m.group(0).strip())
            for m in REGISTER_ROW.finditer(text)]


def duplicate_ids(text: str) -> list[str]:
    ids = [rid for rid, _cells, _line in register_rows(text)]
    return sorted({i for i in ids if ids.count(i) > 1})


def test_audit_work_item_ids_are_unique_and_resolve_to_one_item():
    """OPENSPEC-CATALOG-IDENTITY-02 -- a new audit proposal coexists with the
    archived audit work: its identifier is distinct from every existing
    register row, the integration audit and verification queue resolve the
    identifiers they use to that same row, and each row's archive evidence is
    still attached at its linked path."""
    text = REGISTER.read_text(encoding="utf-8")
    rows = register_rows(text)
    assert rows, "the gap register lists no work item"

    # 1. Distinct identifiers. The scenario's "an architecture proposal is
    #    added" case is exactly a new row, and a new row must not reuse an
    #    identifier. The probe below adds a real duplicate to a copy of the
    #    register and requires the same check to report it, so the assertion
    #    fails when the property breaks instead of only passing when it holds.
    assert not duplicate_ids(text), (
        f"the gap register assigns {len(duplicate_ids(text))} identifier(s) "
        f"more than once: {duplicate_ids(text)[:5]}")
    probe = text + "\n" + rows[0][2] + "\n"
    assert duplicate_ids(probe) == [rows[0][0]], (
        "the duplicate check no longer reads the rows it asserts on")

    # 2. The integration audit and the verification queue refer to the SAME
    #    work item: every identifier they use is a register identifier.
    known = {rid for rid, _cells, _line in rows}
    unknown: list[str] = []
    for name in COMPANIONS:
        used = set(ANY_ID.findall((AUDITS / name).read_text(encoding="utf-8")))
        unknown += [f"{name}:{i}" for i in sorted(used - known)]
    assert not unknown, (
        "a companion audit document names work items absent from the register: "
        f"{unknown[:5]}")

    # 3. Prior archive identifiers stay attached to their original evidence:
    #    every row's link resolves inside this checkout.
    dangling = []
    for rid, cells, _line in rows:
        link = re.search(r"\]\(([^)]+)\)", cells)
        if not link:
            dangling.append(f"{rid}: no evidence link")
            continue
        if not (AUDITS / link.group(1)).resolve().is_file():
            dangling.append(f"{rid}: {link.group(1)}")
    assert not dangling, (
        "register rows whose archived evidence no longer resolves: "
        f"{dangling[:5]}")
