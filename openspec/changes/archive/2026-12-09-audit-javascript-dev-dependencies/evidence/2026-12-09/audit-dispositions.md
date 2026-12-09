# QA-04 maintainer dispositions — 2026-12-09

**Recorded:** 2026-12-09 (the lead, direct) · **Task:** 1.2 of
`audit-javascript-dev-dependencies` — a maintainer disposition for each
reported package entry, distinguishing development-only results from
runtime.

**Toolchain (executed):** Node `v26.11.1`, npm `12.2.3` (the host toolchain —
the pinned QA04 image toolchain `v22.20.0`/`10.9.3` is the procedure's
recorded environment for the 11-25/11-27 audits; this record is the
disposition pass over the reported entries).

**Lockfile identity:**

| Package | Pre-fix sha256 (first 16) | Post-fix sha256 (first 16) |
|---|---|---|
| `ide/vscode-extension` | `faabf00f18d1504f` | `dfc2eedd14fd67d9` |
| `pi-extension` | `85de08c913be68fa` | `0836df29381c4697` |

## The dev-only vs runtime distinction (verified)

`npm audit --omit=dev --audit-level=low` on both packages:

- **vscode-extension runtime-only: 0 entries** (pre-fix and post-fix).
- **pi-extension runtime-only: 0 entries** (pre-fix and post-fix).

Every reported entry is development-only — the lint/build toolchain chains.
No runtime dependency or package export is affected (the 11-27 decision's
boundary holds: the vitest update changed no runtime dependency or export;
this pass changed no runtime dependency either).

## The reported entries and their dispositions

### Fixed in this pass (non-major fixes available)

| Entry | Package | Severity | Disposition |
|---|---|---|---|
| `cross-spawn` | vscode-extension | **critical** (7.0.0–7.1.0) | **FIXED** — non-major fix applied (dev chain; runtime-only stays 0) |
| `cross-spawn` | pi-extension | **critical** (transitive) | **FIXED** — non-major fix applied; `npm audit` now reports 0 vulnerabilities |
| `minimatch` | vscode-extension | low (11.0.6–11.0.9) | **FIXED** — non-major fix applied (dev chain) |

### Deferred to the eslint major window (dev-only, major bumps)

| Entry | Severity | Disposition |
|---|---|---|
| `@typescript-eslint/eslint-plugin` | moderate (4.33.1-alpha.0–8.0.0-alpha.62) | **DEV-ONLY / DEFERRED** — fix path is eslint 8→10 (semver major) |
| `@typescript-eslint/parser` | moderate | **DEV-ONLY / DEFERRED** — same eslint major window |
| `@typescript-eslint/type-utils` | moderate | **DEV-ONLY / DEFERRED** — same eslint major window |
| `@typescript-eslint/utils` | moderate | **DEV-ONLY / DEFERRED** — same eslint major window |
| `eslint` | moderate (5.14.0–9.0.0-rc.0) | **DEV-ONLY / DEFERRED** — the eslint 10 major bump; the lint config is verified in the dev-window pass |
| `file-entry-cache` | moderate | **DEV-ONLY / DEFERRED** — rides the eslint major window |
| `flat-cache` | moderate | **DEV-ONLY / DEFERRED** — rides the eslint major window |
| `glob` | moderate (<=14.0.5) | **DEV-ONLY / DEFERRED** — rides the eslint major window |
| `rimraf` | moderate (2.3.0–3.0.2 \|\| 4.2.0–6.1.3) | **DEV-ONLY / DEFERRED** — rides the eslint major window |

**The deferral rationale, recorded honestly:** all nine are the eslint
toolchain chain (lint-time only — zero runtime exposure, proven by the
runtime-only audits); their fixes are semver-major (eslint 8→10), which
touches the lint configuration. The major-window pass bumps them together
with a lint-config verification. Until then the named audit gate remains
**red on the development tree** by these nine entries — the dispositions
answer every reported entry, and the red state is the recorded expected
state (not an unexamined failure).

## Post-fix state

- vscode-extension: **9 entries** (the eslint chain above), 0 runtime.
- pi-extension: **0 vulnerabilities**.
- Lockfile diff: 2 files, 9 insertions / 7 deletions (dev-only dependency
  updates).