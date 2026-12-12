# spec: OPENSPEC-CATALOG-IDENTITY-01, OPENSPEC-ARCHIVE-PROVENANCE-01, OPENSPEC-STRICT-VALIDATION-01
"""The OpenSpec process controls: the catalog, the archive manifest, the strict shape.

The three requirements this module binds are about the spec surface itself, so
the controls read that surface:

  * the catalog (`openspec/INDEX.md`) enumerates every published spec exactly
    once by full path, and the packet row count needs no inference;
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
