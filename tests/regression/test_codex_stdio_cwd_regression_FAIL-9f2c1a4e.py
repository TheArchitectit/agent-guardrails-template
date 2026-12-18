"""Regression test for the Codex stdio cwd bug (FAIL-9f2c1a4e).

Original bug: a local Guardrails stdio adapter launched by Codex inherited the
previous project's working directory. When that project was moved or deleted,
Windows failed the child process at startup (OS error 267 on the missing cwd).

Fix: scripts/codex_stdio_cwd.py renders a TOML ``cwd`` for the installed
adapter, resolved from the adapter file itself rather than the process cwd.

This test calls the real ``render_cwd`` and proves the rendered directory is
the adapter's own directory even while the current process sits in a different
project directory.
"""

import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

from codex_stdio_cwd import render_cwd  # noqa: E402

try:
    import tomllib
except ImportError:  # pragma: no cover - Python < 3.11 runners
    tomllib = None


class CodexStdioCwdRegression(unittest.TestCase):
    def test_rendered_cwd_is_the_adapter_directory(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            moved_project = root / "old project"
            adapter = root / "Guardrails tools" / "bridge.py"
            adapter.parent.mkdir()
            adapter.write_text("print('ready')\n", encoding="utf-8")
            moved_project.mkdir()

            previous = Path.cwd()
            try:
                # The buggy path used the process cwd; stand somewhere else.
                import os

                os.chdir(moved_project)
                line = render_cwd(adapter)
            finally:
                os.chdir(previous)

            if tomllib is None:
                self.assertIn(adapter.parent.as_posix(), line)
                return
            self.assertEqual(tomllib.loads(line)["cwd"], adapter.parent.as_posix())


if __name__ == "__main__":
    unittest.main()
