# spec: IDE-CLIENT-INITIALIZATION-01
"""The VS Code activation control.

The regression script drives the compiled extension's real `activate()` with a
stubbed `vscode` host and a stubbed fetch: it asserts the first readiness
request uses the workspace-configured URL and the SecretStorage bearer key, and
that an unreachable server leaves the extension activated but disconnected.
This wrapper runs that script and fails when it fails — the script owns the
assertions, so the control is the behavior, not the source text.
"""
from __future__ import annotations

import shutil
import subprocess
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
SCRIPT = (
    REPO / "tests" / "regression"
    / "test_vscode_extension_initialization_regression_FAIL_4c35b1a8.js"
)


def test_activation_initializes_configuration_before_the_first_request():
    node = shutil.which("node")
    assert node, "node is required to run the extension activation control"
    result = subprocess.run([node, str(SCRIPT)], cwd=str(REPO),
                            capture_output=True, text=True, timeout=120)
    assert result.returncode == 0, (
        "the activation regression failed:\n"
        + (result.stderr or result.stdout))
