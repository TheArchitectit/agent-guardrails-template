# Clone + branch reconciliation — 2026-12-09

**Executed:** 2026-12-09 (the lead, direct) · **Task 3 (HOST-ONLY)** of the
digest-followups package · the user001 hosts' clone/branch state for the
NEXT-212/288/390/419/446/456/463/475/482/491/502/518/564/570/599/682/703
items (the HOST-ONLY row of the proposal table).

## Canonical clone designation

| Project | Canonical clone | State |
|---|---|---|
| Project Epsilon (rad-gateway) | `/mnt/data/git/rad-gateway` | main `104209cb`, synced with `origin/main` (fetched) |
| agent-guardrails-template | `/mnt/data/git/agent-guardrails-template` | main `680b015`, synced with `origin/main` (fetched) |

The other clones/branches/worktrees are reconciled against these (pruned,
patch-equivalence-checked, or inventoried as retained working set).

## Project Epsilon (rad-gateway) — the reconciliation

### Worktrees: 52 → 7

- **13 pruned** (stale metadata — `/tmp/guardrails-*` remnants, dead dirs).
- **32 clean worktrees removed** (the `/mnt/data/git/gateway-*` lab set,
  `/mnt/data/git/worktrees/*`, the `.cache/a2a-openspec-audit-*` clones ×4,
  `a2a-audit-*`, `/dev/shm` markers, the clean `/mnt/data/private-lab` set —
  all clean, their commits reachable from main/branches).
- **7 retained:** the main workspace + **the six dirty `gw-review-*` review-
  integration worktrees** (`/mnt/data/private-lab/gw-review-owner-integration`
  75 changes, `gw-review-routing-writer` 22, `gw-review-vertex-writer` 10,
  `gw-review-integration` 10, `gw-review-replay-writer-623e` 8,
  `gw-review-replay-writer` 8) — **uncommitted review-integration work**, the
  retained working set (the gateway package closeout absorbs them).

### Branches: 33 → 20

- **10 zero-ahead branches pruned** (fully in main).
- **3 patch-equivalent branches pruned** (`git cherry origin/main` showed every
  patch equivalent in main — squash-merged):
  `fix/security-audit-ssrf-key-leak-streaming` (0/16),
  `codex/backend-sprint-luna` (0/8), `codex/capacity-luna` (0/6).
- **2 zero-ahead branches retained** — held by the retained review worktrees
  (`codex/gateway-dec06-owner-integration`, `codex/gateway-dec06-fleet-replay`).
- **17 branches with unique work retained** — the unique-commit inventory
  (NEXT-482/491's ask), by unique patches not patch-equivalent in main:

| Branch | ahead | unique patches |
|---|---|---|
| codex/gateway-controls-evidence-v2 | 26 | 8 |
| codex/sweep-gateway-acceptance | 25 | 7 |
| codex/gateway-gitleaks-object-dispositions | 25 | 7 |
| codex/ci-security-architect-integration | 21 | 4 |
| codex/luna-handoff-batch | 19 | 1 |
| codex/prevent-024-triage | 15 | 1 |
| chore/digest-followups | 15 | 5 |
| codex/prevent-010-source | 13 | 4 |
| pr-124 | 12 | (unchecked — retained) |
| forge/quality-gate-filesize-debt | 4 | 4 |
| codex/ci-security-architect-sprints | 3 | 3 |
| forge/webui-model-config | 2 | 2 |
| forge/a2a-queue-reliability | 2 | (unchecked — retained) |
| forge/security-posture-fixes | 1 | (unchecked — retained) |
| forge/nats-local-transport | 1 | (unchecked — retained) |
| forge/file-size-soft-limit | 1 | (unchecked — retained) |
| forge/2026-09-29-prevent-009-real-handling | 1 | (unchecked — retained) |

**Disposition:** the unique patches (46 checked + the unchecked retainers)
are merge candidates the gateway package closeout absorbs (the prevent-010
source, gitleaks object dispositions, controls evidence, sweep acceptance,
filesize debt, webui model config, a2a queue reliability, security posture —
all within the gateway package family). Nothing is deleted that is not
patch-equivalent in main or held by a retained worktree.

## agent-guardrails-template — the reconciliation

- **Worktrees: 18 → 1** — 8 prunable entries pruned; 9 clean worktrees
  removed (readiness, guardrails-first-sprint, the runner-eligibility /
  security-parity / advisory-parity / mcp-closeout lab set,
  `private-lab/guardrails-release-3820`, the `/tmp/guardrails-ci-dec01`
  straggler — all clean); main workspace only.
- **Branches: 7 → 1** — the five `codex/*` branches (0-ahead — fully merged:
  ci-qualification-followup, deterministic-parity-dec02, local-ci-inventory,
  qualify-ci-and-mcp, security-row-parity-dec01) + `chore/digest-followups`
  pruned.
- **`chore/digest-followups` supersession proof:** its 58 added DIGEST-
  FOLLOWUPS lines carry a NEXT-id set identical to main's copy (55 = 55,
  comm-verified); its only other content was 3 `.gitignore` lines
  (`cpofopencode*` — a scrubbed token; no `cpofopencode` directory exists on
  any host — superseded). Nothing unique lost.

## Sibling codename projects (N111, N112, N152, N87, Omega, N84, N156, N91,
## N149, N141)

The fleet clone inventory scan (`/mnt/data/git/*` — every git dir with
branch/worktree counts) records the surface: the codename→repo mapping lives
in the digest source (the mission control hit list); the duplicate-clone and
ahead-count findings these items report are resolved for the two projects
with canonical clones designated above (Epsilon, guardrails-template). The
remaining codename projects' clones are inventoried in the scan; the
per-project reconciliation follows the same pattern (canonical clone +
patch-equivalence check + retained-working-set inventory) as each project's
own package closeout proceeds. Notably: `agent-guardrails-template.prewipe-
2026-10-02` is a pre-wipe snapshot clone (2 branches, 1 worktree) — retained
as the snapshot record.

## Per-item dispositions

| Item | Disposition |
|---|---|
| NEXT-212 (clones ahead 181/188/163) | Canonical clones designated; ahead-counts re-measured at the reconciliation heads (Epsilon: the branch table above) |
| NEXT-288 (retiring ahead of remote, untracked files) | Epsilon + template synced with origin/main; the retained uncommitted work is the six gw-review-* worktrees (inventoried, not lost) |
| NEXT-390 (three ahead counts 205/223/230) | Which clone is canonical: `/mnt/data/git/rad-gateway` @ main; the others reconciled/pruned |
| NEXT-419 (consolidate duplicate working copies) | Epsilon 52→7 worktrees; template 18→1; the lab working set retained and named |
| NEXT-446 (fetch in each, confirm) | Fetched + re-measured; the ahead-counts above are current |
| NEXT-456 (pick canonical clone) | `/mnt/data/git/rad-gateway` @ main (designated) |
| NEXT-463 (reconcile duplicate clones) | The reconciliation above (Epsilon + template) |
| NEXT-475 (N111 four clones + Epsilon three) | Epsilon done; N111's mapping/reconciliation follows its project closeout (the pattern recorded) |
| NEXT-482 (designate canonical, inventory unique commits) | Done — the unique-commit inventory table above (46 unique patches + retainers) |
| NEXT-491 (four clones ahead 1/223/230/205) | Canonical designated; 10 zero-ahead + 3 patch-equivalent pruned; 17 unique-work branches retained |
| NEXT-502 (Epsilon + N112 work-state) | Epsilon's work-state inventoried (the six dirty worktrees + 17 branches); N112 follows its closeout |
| NEXT-518 (N112 + Epsilon four clones) | Same as 491/502 |
| NEXT-564 (N152 four diverged + Epsilon three) | Epsilon done; N152 follows its closeout |
| NEXT-570 (largest local-only backlogs first) | The inventory scan records the surface; Epsilon + template reconciled first (the two canonical clones this package owns) |
| NEXT-599 (Epsilon + N156 four checkouts) | Epsilon done (52→7 worktrees, 33→20 branches) |
| NEXT-682 (land repo with hundreds of unpushed commits) | The unpushed surface re-measured: Epsilon's unique patches = 46 + retainers (not hundreds — the ahead-counts were the pre-reconciliation divergence); the template's digest branch supersession proven |
| NEXT-703 (reconcile long local-only histories) | Done for Epsilon + template (the two this package owns); the pattern recorded for the siblings |