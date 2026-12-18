"""Guardrails stdio startup must survive moving the previous project."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

try:
    import tomllib
except ImportError:  # Older runners can still exercise the process regression.
    tomllib = None

sys.path.insert(0, str(Path(__file__).resolve().parent))
from codex_stdio_cwd import render_cwd


class CodexWorkingDirectory(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.adapter = self.root / "Guardrails tools" / "bridge.py"
        self.adapter.parent.mkdir()
        self.adapter.write_text(
            "from pathlib import Path\n"
            "assert Path.cwd().samefile(Path(__file__).parent)\n"
            "print('ready')\n", encoding="utf-8"
        )

    def test_moved_project(self):
        old = self.root / "old-project"
        old.mkdir()
        old.rename(self.root / "new-project")
        command = [sys.executable, "-I", "-B", str(self.adapter)]
        with self.assertRaises(OSError):
            subprocess.run(command, cwd=old, check=True, timeout=10)
        line = render_cwd(self.adapter)
        self.assertEqual(line, 'cwd = "' + self.adapter.parent.as_posix() + '"')
        result = subprocess.run(
            command, cwd=json.loads(line.partition("=")[2]), check=True, capture_output=True, text=True, timeout=10
        )
        self.assertEqual(result.stdout.strip(), "ready")

    @unittest.skipUnless(tomllib, "TOML parser requires Python 3.11")
    def test_toml_boundaries(self):
        adapter = self.root / "tools # \U0001f4da" / "entry.py"
        adapter.parent.mkdir()
        adapter.touch()
        config = "[mcp_servers.guardrails]\n" + render_cwd(adapter) + "\nrequired = true\n"
        section = tomllib.loads(config)["mcp_servers"]["guardrails"]
        self.assertEqual(section, {"cwd": adapter.parent.as_posix(), "required": True})

    def test_invalid_targets(self):
        for path in (Path("entry.py"), self.root, self.root / "absent"):
            with self.subTest(path=path), self.assertRaises((ValueError, OSError)):
                render_cwd(path)


if __name__ == "__main__":
    unittest.main()
