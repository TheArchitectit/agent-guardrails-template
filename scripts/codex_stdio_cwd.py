"""Emit only the Codex cwd setting for an installed Guardrails stdio adapter."""

import argparse
import json
from pathlib import Path


def render_cwd(entrypoint: Path) -> str:
    """Return a TOML assignment for the adapter, independent of project cwd."""
    if not entrypoint.is_absolute():
        raise ValueError("use an absolute adapter path")
    path = entrypoint.resolve(strict=True)
    if not path.is_file():
        raise ValueError("expected an installed adapter file")
    # JSON basic strings are valid here. Preserve non-BMP characters rather
    # than emitting surrogate pairs, which TOML rejects.
    directory = path.parent.as_posix()
    if any(ord(c) < 32 or ord(c) == 127 for c in directory):
        raise ValueError("unexpected control character in the adapter directory")
    return "cwd = " + json.dumps(directory, ensure_ascii=False)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("adapter", type=Path, help="Absolute path to the trusted stdio entry point")
    args = parser.parse_args()
    try:
        line = render_cwd(args.adapter)
    except (OSError, RuntimeError, ValueError):
        parser.error("use the absolute path of an existing, trusted stdio adapter file")
    print(line)


if __name__ == "__main__":
    main()
