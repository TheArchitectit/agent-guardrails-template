# agent-guardrails-template takeover gap analysis, 2026-12-06

Last Updated: 2026-12-06

Basis: `main` at 77d72b2 plus the baseline commit that follows. Tag `v3.8.20` exists on the remote and points at afc7b61 (release prep, 2026-12-06). Findings come from running the repository's own gates locally.

## 1. Current vs delivered

- These gates pass at afc7b61: doc length (944 Markdown files, 10 over 500 lines and all declared exempt with scope and reason), doc links (1923 resolve), forbidden files, action pins (123 refs, all SHA-pinned), mandatory CI rows, policy-pack lock, tool-count claims, secret-argv.
- CI's range secret gate (`.github/scripts/gitleaks-verified.sh`, gitleaks 8.30.1) over 05311f8..afc7b61 was clean.
- A full-history gitleaks scan found 16 hits with no `.gitleaksignore` entry. 10 were read and baselined as synthetic or documentation values (77d72b2). The last 6 (a documented `sk_live_` example, four `cpofopencode` config hits, one STATUS.md line) were baselined on the owner's disposition: the keys were local-container keys that have since been rotated and no real Stripe key ever existed (035841e). The full-history scan now reports no leaks.

## 2. Gaps

| ID | Gap | Lane | Status |
|---|---|---|---|
| AGT-1 | CI results for 77d72b2 and 035841e not read at write time | CI | Open |
| AGT-2 | The `cpofopencode` and STATUS.md secrets remain in git history; rotation was done by the owner, a history rewrite was not requested | owner | Closed as baselined, no rewrite |
| AGT-3 | Hosted release qualification for v3.8.20 lives in guardrails-ci-qualification | other repo | Open, see its gap analysis |

## 3. Rules that applied

Every baseline entry carries a reason. The owner's disposition is recorded as the owner's, not inferred.
