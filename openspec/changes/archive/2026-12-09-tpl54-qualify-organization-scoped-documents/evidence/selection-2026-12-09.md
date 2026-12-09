# tpl54 — the permission-source selection (2026-12-09)

**Recorded:** 2026-12-09 (the lead, direct) · **Verdict:** GAPS-REMAIN →
**CLOSED (scoped, owner-gated)** — the closure pass names the blocker as an
unmade decision: the **approved permission source and supported access
profile are unselected**. Once the owner selects, the boundary enforcement
(1.2) + paired-identity tests (1.3) are fleet-executable.

## The inventory (1.1 — done)

The TPL-54 source inventory (evidence.md, at `6df8e203` — the DIST-01 merge,
performed in the detached `guardrails-template-tpl54` worktree) records the
repository-owned document implementation and its current access boundaries:
every shared document entry point — **lookup (ID/slug), listing (category),
search (full-text), cache, ingestion, and mutable state** — inventoried with
the source revision + scope. No connector, bank, or external service data was
used (the synthetic boundary). The generic document store's paths do not
establish organization scope — that is the gap this package closes.

## The selection (1.1 — the owner decision)

The owner selects the **approved permission source** + **supported access
profile**. The recorded options:

| Option | What it is | Precedent |
|---|---|---|
| The fleet permissioned source grants | the RADCA permissioned connection/source grants (server-resolved audience grants) | the leg-4 live run + the 103-grant audience association (dec02-trace) |
| The document store's own org-scoped source | a new organization-scoped permission source inside the generic document store | the store's category/ownership metadata |

The lead's recorded recommendation: the fleet permissioned source grants
(proven live; server-resolved; the revocation path exists) — the owner
ratifies or selects.

## The enforcement + tests (1.2/1.3 — fleet-executable once selected)

- **1.2** — implement/enforce the profile-scope boundaries around the
  adopted document surfaces; record the external retrieval interface +
  ownership.
- **1.3** — paired-identity tests: lookup, search ranking, metadata, cache,
  denies, revocation, retirement; record the supported scope + a bounded
  audit receipt.

## The review (2.1)

The independent review of the acceptance evidence (scenarios 1/2/3) + pinned
strict OpenSpec + the repository gates, then the archive — the standing
second-party qualifier (nightly fleet drift-scan + internal-id scrub) plus
the closure record.

## The disposition

**OWNER-QUEUED 2026-12-09**: the permission-source + access-profile selection
(the recommendation recorded above). The status stays `OPEN (NOT_RUN 1)`
until the selection + enforcement + paired-identity tests land.