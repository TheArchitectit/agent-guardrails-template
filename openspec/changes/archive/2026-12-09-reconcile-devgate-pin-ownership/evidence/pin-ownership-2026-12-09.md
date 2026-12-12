<!-- spec: DEVGATE-PIN-OWNERSHIP-01, DEVGATE-PIN-OWNERSHIP-02 -->
# TPL-37 — DevGate pin ownership + clean-fetch evidence (2026-12-09)

**Recorded:** 2026-12-09 (the lead, direct) · **Package:**
`reconcile-devgate-pin-ownership` · the pin-ownership record the audit named
("no clean authorized fetch validation; pin claim UNVERIFIED-OFFLINE").

## 1. The pin (task 1)

Ordinary template CI's current root `.devgate`:

- **The selected pin: `8ccb4467c70614c37f4a533428d2aa1e09a80517`** — the
  fixture checkout's HEAD (`git -C .devgate log -1` → `8ccb446 feat(fw-
  charset-01): strict_zero scop…`).
- **The fixture's nature (recorded, not a defect):** `/.devgate/` is a
  **gitignored fixture** (`.gitignore:78`), not a tracked gitlink at HEAD
  (`git ls-tree HEAD .devgate` is empty); its `.git` is a gitdir file
  (`gitdir: ../.git/modules/.devgate`). The pin ownership is specified as the
  fixture's immutable pin — the 2026-12-04 closure's UNVERIFIED-OFFLINE note
  is now verified with authorized source access.

## 2. The branch-only lineage evidence (task 2)

- **Import commit `abc8c730e066a3377d4cac83d6605d249c6bf5b2`** and
  **proposed engine pin `17b3369908a2e1f4b7356fde0486d179c81eedcd`**: treated
  as **branch-only evidence** — neither resolves from the authorized remote's
  fetched branches (`git cat-file -t` after `git fetch origin`: MISSING for
  both; the import branch's lineage does not survive on the remote's branch
  set). They are the import-branch lineage record: the consumer build
  propagates **this one immutable pin (`8ccb446…`) consistently through
  assembly and bootstrap** — not the import branch's pins.

## 3. The clean authorized fetch validation (task 3)

Two validations at the authorized URL
(`https://github.com/TheArchitectit/DevGate-Agentic-Framework.git`):

1. **The fixture's own fetch:** `git -C .devgate fetch origin` (all branches +
   tags) → `8ccb4467` resolves; `git branch -r --contains 8ccb4467` →
   `origin/main` (+ the audit/sprint branches); `git tag --contains` →
   `v1.3.0`, `v1.3.1`, `v1.3.10`, … — the pin is remote-reachable on main and
   under tags.
2. **The clean standalone fetch:** a fresh bare single-branch clone of the
   authorized URL (`git clone --bare --single-branch --branch main …`) →
   `git cat-file -t 8ccb4467` → **commit** — the clean authorized standalone
   fetch resolves to the selected commit.

**The affected scripts and tests (validated before the ownership change):**
the three CI scripts the template workflows consume at the pin —
`.devgate/scripts/guardrails-scan.mjs`, `.devgate/scripts/semantic-scan.mjs`,
`.devgate/scripts/regression_check.py` (all present at `8ccb446`);
`node --check .devgate/scripts/guardrails-scan.mjs` → clean; the consuming
workflows (`.github/workflows/guardrails-build.yml`,
`.github/workflows/regression-guard.yml`) reference `.devgate/scripts/…`.

## 4. The record (task 4)

| Item | Value |
|---|---|
| Selected pin (assembly + bootstrap) | `8ccb4467c70614c37f4a533428d2aa1e09a80517` |
| Fixture nature | gitignored fixture (`.gitignore:78`); gitdir → `.git/modules/.devgate` |
| Remote | `DevGate-Agentic-Framework` (authorized URL above) |
| Remote reachability | origin/main + tags v1.3.0+ |
| Clean standalone fetch | resolves (bare single-branch clone) |
| Import commit `abc8c730…` | branch-only lineage evidence (not remote-resolvable) |
| Engine pin `17b33699…` | branch-only lineage evidence (not remote-resolvable) |
| DG-08 | preserved as the reusable-bootstrap item (the bootstrap propagates the one pin) |

Recorded **without private repository topology** (the authorized URL is the
public GitHub remote; no private host paths in the record).