# spec: VSCODE-EXTENSION-LINTING-01
"""The VS Code extension's ESLint contract.

The package-scoped config must be the one the existing `lint` script runs, the
parser/plugin dependencies must be the locked ones, and the run must report both
a parser error and a rule violation — a lint script that exits 0 on broken input
is not a control. The positive run is the package's own source tree.
"""
from __future__ import annotations

import json
import shutil
import subprocess
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
PKG = REPO / "ide" / "vscode-extension"
MANIFEST = PKG / "package.json"

TS_violation = "const anyValue: any = 1;\n"


def npm() -> str:
    found = shutil.which("npm")
    assert found, "npm is required to run the extension's lint script"
    return found


def run_eslint(*paths: str) -> subprocess.CompletedProcess:
    # The control must exercise the package's locked toolchain. `npm exec`
    # falls back to fetching a current ESLint from the registry when the
    # devDependencies are absent, which silently tests a different toolchain
    # (ESLint 10 no longer reads .eslintrc.json), so require the local binary.
    found = shutil.which("eslint", path=str(PKG / "node_modules" / ".bin"))
    assert found, (
        "the extension's locked devDependencies are not installed; run "
        "'(cd ide/vscode-extension && npm ci --no-audit --no-fund)' first")
    return subprocess.run(
        [found, *paths, "--ext", "ts"],
        cwd=str(PKG), capture_output=True, text=True, timeout=300)


def test_lint_script_runs_the_package_scoped_config_cleanly():
    manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))
    assert manifest["scripts"]["lint"] == "eslint src --ext ts", \
        "the lint script no longer runs the package-scoped ESLint config"
    config = PKG / ".eslintrc.json"
    assert config.is_file(), "the package-scoped ESLint config is missing"
    parsed = json.loads(config.read_text(encoding="utf-8"))
    assert parsed["root"] is True, "the config is not package-scoped (root=true)"
    assert parsed["parser"] == "@typescript-eslint/parser", \
        "the TypeScript parser is not configured"
    assert "@typescript-eslint" in parsed.get("plugins", []), \
        "the TypeScript plugin is not configured"
    for dependency in ("eslint", "@typescript-eslint/parser",
                       "@typescript-eslint/eslint-plugin"):
        assert dependency in manifest.get("devDependencies", {}), \
            f"{dependency} is not a declared development dependency"
    assert (PKG / "package-lock.json").is_file(), \
        "the extension has no lockfile to pin the lint toolchain"
    result = subprocess.run([npm(), "run", "lint", "--silent"], cwd=str(PKG),
                            capture_output=True, text=True, timeout=300)
    assert result.returncode == 0, (
        "the extension source does not lint clean:\n"
        + (result.stdout or result.stderr)[-2000:])


def test_lint_reports_a_rule_violation_and_a_parser_error():
    violation = PKG / "lint-probe-violation.ts"
    broken = PKG / "lint-probe-broken.ts"
    try:
        violation.write_text("const anyValue: any = 1;\n", encoding="utf-8")
        result = run_eslint("lint-probe-violation.ts")
        assert result.returncode != 0, (
            "a rule violation (explicit any) passed the lint configuration")
        assert "no-explicit-any" in (result.stdout + result.stderr), \
            "the reported failure is not the configured rule"

        broken.write_text("const value: = 1;\n", encoding="utf-8")
        result = run_eslint("lint-probe-broken.ts")
        assert result.returncode != 0, "a parser error passed the lint configuration"
        combined = (result.stdout + result.stderr).lower()
        assert "parsing error" in combined or "error" in combined, \
            "the parser failure was not reported as an error"
    finally:
        violation.unlink(missing_ok=True)
        broken.unlink(missing_ok=True)
