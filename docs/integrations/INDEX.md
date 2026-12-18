# Integrations

How to wire Agent Guardrails into each supported AI coding platform.

| Document | Purpose |
|----------|---------|
| [agents-and-skills-setup.md](agents-and-skills-setup.md) | Cross-platform setup of guardrails skills, agents, and hooks |
| [claude-code.md](claude-code.md) | Integrate guardrails with Claude Code via skills and hooks |
| [copilot.md](copilot.md) | Integrate guardrails with GitHub Copilot via repo instructions |
| [cursor.md](cursor.md) | Integrate guardrails with Cursor using markdown rules |
| [opencode.md](opencode.md) | Wire guardrails into OpenCode's multi-agent config |
| [windsurf.md](windsurf.md) | Integrate guardrails with Windsurf via `.windsurfrules` |
| [atlas-cloud.md](atlas-cloud.md) | Route guardrails' AI-backed checks through the Atlas Cloud open-source sponsorship (OpenAI-compatible) |

## Codex with an installed stdio adapter

A local stdio adapter can fail before initialization when a resumed chat or
a subagent inherits a project directory that has moved. Set the adapter's
working directory to its own stable installation directory. Keep the project
directory from the hook event for workspace and file checks.

For a trusted adapter you already installed, run the following from the
repository root with the **absolute path of the adapter entry point**. For
an interpreted adapter, pass the script path, not the Python executable.

```sh
python scripts/codex_stdio_cwd.py "/absolute/path/to/adapter/bridge.py"
```

Copy the single `cwd` assignment into the existing
`[mcp_servers.guardrails]` table in your Codex configuration. Replace an
existing `cwd` line instead of adding a duplicate. Use absolute paths for
the executable and adapter arguments. Review any other relative paths
before changing their base directory. Keep the executable, credentials,
required flag, approvals and hook trust settings unchanged.

The helper resolves symlinks, reads no credentials and never edits the
configuration. Point it at a stable, trusted installation outside a movable
checkout. Regenerate the line if that installation moves. This applies to
a local adapter only. The repository's HTTP service and HTTP smoke test
do not need a local working directory.

Open a fresh Codex process and verify the directory with
`codex mcp get guardrails`. Check the tool list from a new thread, then
repeat with a moved test project. An already running parent can keep its
old registration. Reopen it in a valid project directory if needed.
See [Codex MCP settings](https://developers.openai.com/codex/mcp/).
