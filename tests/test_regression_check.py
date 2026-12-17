# spec: REGRESSION-GUARD-COMMITTED-DIFF-01, REGRESSION-GUARD-COMMITTED-DIFF-02
"""Committed-CI-range and local-patch coverage for the regression gate.

The gate resolves its project root by LAYOUT (root-anchor-01/-03), so a test
cannot import it from this tree and chdir into a fixture: the gate would
evaluate this repository, not the fixture. Each test therefore builds a
temporary consumer-layout repository that carries a copy of scripts/, the
scope contract, a fixture registry and rule set, and runs the gate exactly as
CI does (subprocess, --json), reading the leading JSON document from stdout.
"""
from __future__ import annotations

import json
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
from scripts import regression_check as rc  # noqa: E402

SENTINEL_RULES = {"rules": [{
    "rule_id": "FIXTURE-001", "name": "benign sentinel fixture",
    "pattern": "DENY_SENTINEL", "forbidden_context": "ALLOW_SENTINEL",
    "file_glob": ["*.txt"],
    "severity": "warning", "enabled": True,
}]}


class RegressionGateFixture(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.repo = Path(self.tmp.name)
        shutil.copytree(ROOT / "scripts", self.repo / "scripts",
                        ignore=shutil.ignore_patterns("__pycache__"))
        (self.repo / ".guardrails").mkdir()
        shutil.copy(ROOT / ".guardrails" / "scope.json",
                    self.repo / ".guardrails" / "scope.json")
        self.registry = self.repo / "registry.jsonl"
        self.registry.write_text("")
        self.rules = self.repo / "rules"
        self.rules.mkdir()
        (self.rules / "pattern-rules.json").write_text(json.dumps(SENTINEL_RULES))
        self.git("init", "-q")
        self.git("config", "user.email", "fixture@example.invalid")
        self.git("config", "user.name", "Fixture")
        Path(self.repo / "sample.txt").write_text("base\n")
        self.git("add", "sample.txt")
        self.git("commit", "-qm", "fixture base")
        self.base = self.git("rev-parse", "HEAD").strip()

    def tearDown(self):
        self.tmp.cleanup()

    def git(self, *args):
        return subprocess.run(["git", *args], cwd=self.repo, check=True,
                              text=True, capture_output=True,
                              stdin=subprocess.DEVNULL).stdout

    def run_gate(self, *args, cwd=None):
        """Run the gate from the given layout root (default: the fixture)."""
        root = Path(cwd) if cwd else self.repo
        return subprocess.run([
            sys.executable, str(root / "scripts" / "regression_check.py"),
            *args,
            "--registry", str(self.registry), "--rules", str(self.rules),
            "--json", "--no-audit",
        ], cwd=root, text=True, capture_output=True,
            stdin=subprocess.DEVNULL)

    def gate_json(self, *args, cwd=None):
        proc = self.run_gate(*args, cwd=cwd)
        doc = None
        if proc.stdout.startswith("{"):
            doc, _ = json.JSONDecoder().raw_decode(proc.stdout)
        return proc, doc

    def commit_file(self, name, text, message):
        Path(self.repo / name).write_text(text)
        self.git("add", name)
        self.git("commit", "-qm", message)
        return self.git("rev-parse", "HEAD").strip()

    def copy_layout_into(self, target: Path) -> Path:
        """Give a clone its own scripts/ + scope contract (consumer layout)."""
        shutil.copytree(ROOT / "scripts", target / "scripts",
                        ignore=shutil.ignore_patterns("__pycache__"))
        (target / ".guardrails").mkdir(exist_ok=True)
        shutil.copy(ROOT / ".guardrails" / "scope.json",
                    target / ".guardrails" / "scope.json")
        return target

    # -- REGRESSION-GUARD-COMMITTED-DIFF-01 --------------------------------

    def test_committed_range_detects_added_sentinel_and_clean_control(self):
        head = self.commit_file("sample.txt", "base\nDENY_SENTINEL\n",
                                "benign fixture change")
        proc, doc = self.gate_json("--base", self.base, "--head", head)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(doc["issue_count"], 1)
        self.assertEqual(doc["issues"][0]["violations"][0]["rule_id"], "FIXTURE-001")
        # The range was really evaluated: one file, not a vacuous green.
        self.assertEqual(doc["files_scanned"], 1)
        self.assertFalse(doc["vacuous"])

    def test_clean_range_and_invalid_ranges_fail_closed(self):
        head = self.commit_file("other.txt", "unmatched clean control\n",
                                "clean range control")
        proc, doc = self.gate_json("--base", self.base, "--head", head)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(doc["issue_count"], 0)
        self.assertEqual(doc["files_scanned"], 1)
        self.assertFalse(doc["vacuous"])

        proc, _ = self.gate_json("--base", head, "--head", head)
        self.assertEqual(proc.returncode, 2)
        self.assertIn("empty", proc.stderr)

        proc, _ = self.gate_json("--base", "missing-fixture-revision", "--head", head)
        self.assertEqual(proc.returncode, 2)
        self.assertIn("unavailable", proc.stderr)

        with self.assertRaisesRegex(ValueError, "both"):
            rc.resolve_ci_range("", None)

    def test_pr_range_uses_merge_base_and_excludes_base_only_content(self):
        self.git("checkout", "-qb", "pr-head", self.base)
        pr_head = self.commit_file("pr.txt", "head-only change\n", "PR head")

        self.git("checkout", "-qb", "advanced-base", self.base)
        advanced = self.commit_file("base-only.txt", "DENY_SENTINEL\n",
                                    "base advanced after fork")

        # PR mode scans common ancestor -> head. The sentinel exists only on
        # the advanced base side and must not contaminate the PR patch.
        proc, doc = self.gate_json(
            "--base", advanced, "--head", pr_head, "--merge-base")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(doc["issue_count"], 0)
        self.assertEqual(doc["files_scanned"], 1)
        self.assertFalse(doc["vacuous"])

        # Push mode with a base that is not an ancestor fails closed instead
        # of scanning a misleading range.
        proc, _ = self.gate_json("--base", advanced, "--head", pr_head)
        self.assertEqual(proc.returncode, 2)
        self.assertIn("not an ancestor", proc.stderr)

    def test_shallow_history_fails_closed(self):
        self.commit_file("later.txt", "later\n", "later")
        shallow_root = Path(tempfile.mkdtemp(dir=self.tmp.name)) / "clone"
        subprocess.run(["git", "clone", "--quiet", "--depth=1", "--no-local",
                        f"file://{self.repo}", str(shallow_root)], check=True,
                       text=True, capture_output=True, stdin=subprocess.DEVNULL)
        self.copy_layout_into(shallow_root)
        self.assertEqual(
            subprocess.run(["git", "rev-parse", "--is-shallow-repository"],
                           cwd=shallow_root, check=True, text=True,
                           capture_output=True).stdout.strip(), "true")
        head = subprocess.run(["git", "rev-parse", "HEAD"], cwd=shallow_root,
                              check=True, text=True, capture_output=True).stdout.strip()
        proc, _ = self.gate_json(
            "--base", head, "--head", head, "--merge-base", cwd=shallow_root)
        self.assertEqual(proc.returncode, 2)
        self.assertIn("shallow", proc.stderr)

    def test_pr_with_multiple_best_merge_bases_fails_closed(self):
        self.git("checkout", "-qb", "left", self.base)
        left = self.commit_file("left.txt", "left side\n", "left")
        left_tree = self.git("rev-parse", "HEAD^{tree}").strip()

        self.git("checkout", "-qb", "right", self.base)
        right = self.commit_file("right.txt", "right side\n", "right")
        right_tree = self.git("rev-parse", "HEAD^{tree}").strip()

        # Criss-cross commits with the same two parents have two best common
        # ancestors; neither side may choose one silently.
        merge_left = self.git("commit-tree", left_tree, "-m", "merge left",
                              "-p", left, "-p", right).strip()
        merge_right = self.git("commit-tree", right_tree, "-m", "merge right",
                               "-p", right, "-p", left).strip()
        bases = self.git("merge-base", "--all", merge_left, merge_right).split()
        self.assertEqual(set(bases), {left, right})
        proc, _ = self.gate_json(
            "--base", merge_left, "--head", merge_right, "--merge-base")
        self.assertEqual(proc.returncode, 2)
        self.assertIn("ambiguous", proc.stderr)

    # -- REGRESSION-GUARD-COMMITTED-DIFF-02 --------------------------------

    def test_local_staged_unstaged_and_mixed_content_are_scanned(self):
        Path(self.repo / "sample.txt").write_text("base\nDENY_SENTINEL staged\n")
        self.git("add", "sample.txt")
        proc, doc = self.gate_json("--staged")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(doc["issue_count"], 1)

        self.git("reset", "-q")
        Path(self.repo / "sample.txt").write_text("base\nDENY_SENTINEL unstaged\n")
        proc, doc = self.gate_json("--unstaged")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(doc["issue_count"], 1)

        Path(self.repo / "sample.txt").write_text("base\nDENY_SENTINEL staged\n")
        self.git("add", "sample.txt")
        Path(self.repo / "sample.txt").write_text(
            "base\nDENY_SENTINEL staged\nALLOW_SENTINEL unstaged\n")
        proc, doc = self.gate_json("--all")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        # Patch-local: the staged DENY line is still reported even though the
        # forbidden-context marker appears only in the unstaged patch.
        self.assertEqual(doc["issue_count"], 1)


if __name__ == "__main__":
    unittest.main()
