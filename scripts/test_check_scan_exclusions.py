"""Tests for check_scan_exclusions.py (NEXT-561). Run: python scripts/test_check_scan_exclusions.py"""
import json
import shutil
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import check_scan_exclusions as c  # noqa: E402

REPO = HERE.parent


class T(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        (self.tmp / ".guardrails").mkdir()
        shutil.copy(REPO / ".gitleaks.toml", self.tmp / ".gitleaks.toml")
        shutil.copy(REPO / ".guardrails/scan-exclusions.json", self.tmp / ".guardrails/scan-exclusions.json")
        self.man = self.tmp / ".guardrails/scan-exclusions.json"

    def tearDown(self):
        shutil.rmtree(self.tmp)

    def load(self):
        return json.loads(self.man.read_text())

    def save(self, d):
        self.man.write_text(json.dumps(d))

    def test_real_repo_passes_and_is_not_vacuous(self):
        self.assertEqual(c.check(REPO), [])
        self.assertGreaterEqual(len(c.toml_paths((REPO / ".gitleaks.toml").read_text())), 4)

    def test_exclusion_without_entry_fails(self):
        d = self.load(); d["exclusions"].pop(0); self.save(d)
        self.assertTrue(any("without manifest entry" in e for e in c.check(self.tmp)))

    def test_stale_entry_fails(self):
        d = self.load(); d["exclusions"].append({"pattern": "x", "owning_scan": "a", "reason": "b"}); self.save(d)
        self.assertTrue(any("stale" in e for e in c.check(self.tmp)))

    def test_empty_owner_fails(self):
        d = self.load(); d["exclusions"][0]["owning_scan"] = " "; self.save(d)
        self.assertTrue(any("empty owning_scan" in e for e in c.check(self.tmp)))

    def test_missing_manifest_fails(self):
        self.man.unlink()
        self.assertTrue(any("unreadable" in e for e in c.check(self.tmp)))

    def test_zero_exclusions_is_failure_not_pass(self):
        (self.tmp / ".gitleaks.toml").write_text("[allowlist]\n")
        self.assertTrue(any("vacuous" in e for e in c.check(self.tmp)))


if __name__ == "__main__":
    unittest.main()
