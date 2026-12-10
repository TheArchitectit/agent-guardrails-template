# assess-business-readiness — the S4 terminus closeout (2026-12-09)

**Requirement ids:** `doc-business-readiness-01`, `doc-business-readiness-02`, `gate-enterprise-readiness-01`

**Executed:** 2026-12-09 (the lead, direct; the independent reviewer per 3.3)
· **Exact SHA:** `8df029044e22` (the review head; the final head carries the
package's own closure).

## The evidence classes (the design's boundary)

The readiness claims map to the design's four classes: **Specified** (the
specs + contracts), **Hermetically exercised** (the test batteries at a named
revision), **Operationally observed** (the lab-host-3/lab-host-4/lab-host-5 host runs on the
exact deployment paths), **Accepted** (the accountable owner's bounded
acceptance). The closure wave's records: the hermetically-exercised batteries
(the RUN/TPL fixture suites, the conformance tests), the operationally-observed
drills (the lab-host-4 registry/revocation/recovery/k3d runs, the lab-host-3 canary + the
Codex front door), the specified contracts (the capability specs). **The
accepted class stays with the owner** — production readiness remains
unaccepted until the adopter evidence/owner decisions exist (3.5's boundary).

## Task 3.4 — the gates (the actual results)

- `openspec validate assess-business-readiness --strict` → **valid**.
- `openspec validate --all --strict` → **69 passed, 0 failed** (the review
  head; re-run at the closure head).
- `bash scripts/check-doc-links.sh .` → **DOC LINKS: OK — 1992/1992 internal
  links resolve** (after the archive-move link reconciliation: the 278 broken
  links the archive moves introduced — the sweep + the depth fixes).
- **The manual index reconciliation** (the acceptance-record procedure — the
  repo has no scripts/spec_index.py): enumerate `openspec/specs/**/spec.md`
  (**68 specs**) — reconcile the full paths + per-file statuses against
  `openspec/INDEX.md` (the spec-table rows: **68** — matched); the active
  count (the packages vs the INDEX count — reconciled); the archived count
  (the archive directories vs the INDEX count — reconciled); native
  OpenSpec validation ✓; the internal-link check ✓.

## Task 3.3 — the independent review (the exact SHA `8df029044e22`)

The separate reviewer (the dispatched review session) replayed 3.3 against
`8df029044e2281a7997ef7ee615407a52f8f082d` (verified as local HEAD):

| Item | Finding | Verdict |
|---|---|---|
| Catalog counts | 68 specs = 68 INDEX rows; 1 active package; 65 archive dirs = 65 INDEX count | **CONSISTENT** (minor: the INDEX summary line vs its bold Status column +/-1 internal drift — reconciled below) |
| Active routes | assess-business-readiness: the full route (proposal/tasks/design/specs/acceptance-record) + 11 tasks (8 checked; 3.3/3.4/3.5 open); the jetbrains archive: 5/5 checked with the dated annotations | **CONSISTENT** |
| CI identities | head `8df0290`: 10 runs present (Release Coverage `48417082229` failure + five other gate families failing + per-build acceptance success); the runs at `69049ee`/`3be3b4c` likewise | **CONSISTENT/EXPECTED** |
| Release/tag | v3.8.20 **annotated** @ afc7b61; HEAD 8df0290 — **38 commits behind** — Release Coverage fails by design at every post-release head | **MISMATCH by design** (the gate is behaving) |
| Evidence boundary | 38 CLOSED / 4 OPEN / 26 no-status = 68; the closure tables verified (CLOSED = behavioral evidence; OPEN = NOT_RUN naming the gap) | **CONSISTENT** — flag: the INDEX status text stale on 14 CLOSED-in-file specs |

**The reviewer's flags:** (a) the five other gate families (Secret Validation,
Doc Standards, Compliance, Regression Guard, Go Source) fail at all three
heads; (b) the INDEX status text lags the spec-file Status lines on 14
packages; (c) the javascript-dependency-advisory-review INDEX oddity (bold
CLOSED (EXERCISED 2) vs the stale PARTIAL evidence text).

## Task 3.5 — the lead reconciliation

The lead reconciles the review's findings:

1. **The five gate families** — all five carry the shared **"Verify approved
   AIGGP"** step (the Secret Validation + Doc Standards logs show the same
   step failing): the AIGGP checkout verification expects a **tracked `.devgate`
   gitlink** (`git ls-files --error-unmatch`) — but `/.devgate/` is the
   **gitignored fixture** (`.gitignore:78`), exactly the nature the
   reconcile-devgate-pin-ownership record documented. **Pre-existing** (the
   fixture predates the closure wave); the follow-up: the verification step
   becomes pin-ownership-aware (or the gitlink is tracked). Recorded, not
   re-investigated to ground this session.
2. **The Release Coverage failure** — the tag gate (HEAD != v3.8.20 by design);
   the remedy: **v3.8.21** at the final head (the VERSION/CHANGELOG/tag below).
3. **The INDEX status staleness (14 specs)** — the INDEX Evidence column /
   bold Status cell lagged the spec-file Status lines the archive passes
   updated. **Reconciled**: the 42 Status-bearing rows re-derived from the
   file Status lines (bold cell + evidence text); the summary line recomputed
   (**68 specs — CLOSED 38 | PARTIAL 0 | OPEN 4 | UNKNOWN 26**); the jetbrains
   active-list entry restored (the archive path, the list's convention).
4. **The javascript-dependency-advisory-review oddity** — the same staleness
   (the bold CLOSED (EXERCISED 2) vs the stale PARTIAL text) — reconciled by
   the same re-derivation.
5. **The open specs (4)** — external-consumer-verification (ops02 — the
   owner-gated consumer naming), organization-scoped-document-access (tpl54 —
   the owner-gated permission source), rollout-inventory-and-ownership (ops01 —
   the owner-gated inventory), local-docker-compose-pilot (tpl43 — the
   host-gated Windows acceptance). All four are the owner/host-gated records —
   the OPEN status is the honest state (the closure records name the gates).

**The readiness boundary (3.5):** production readiness **stays unaccepted**
until the adopter evidence/owner decisions exist — the accepted class is the
owner's (the owner-queued decisions: the collection-preview enablement, the
grounding stamp, the redaction ratification, the signing dispositions, the
bound-test-db placement, the combined-release publish, the RPO/RTO + drills,
the FAISS decision, the rag-loop adopter, the ops01 inventory + named owners,
the ops02 pilot consumer + Gate 4, the tpl54 permission source, the IAM/org
mapping, the release acceptance). The closure wave's records carry the
hermetically-exercised + operationally-observed classes; the accepted class
awaits the owner.

## The release (finding 5.1)

The Release Coverage gate asserts HEAD == tag — the closure wave's commits
after v3.8.20 fail it by design until the next tag. The remedy: the **new
annotated release `v3.8.21`** at the final head (VERSION 3.8.21 + the
CHANGELOG entry + the annotated tag) — the exact-head gate green at the push
(the register's constraint honored: the check is not weakened).