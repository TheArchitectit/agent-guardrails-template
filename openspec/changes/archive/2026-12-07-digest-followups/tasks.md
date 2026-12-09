# Tasks

- [x] 1. NEXT-407 rate limit leg of the single exposure registry test
- [x] 2. NEXT-407 owner decision: should CORS read the registry, or is the documented difference the intended design?
  — **OWNER-QUEUED 2026-12-09**: the owner decision on whether CORS reads the
  single exposure registry or the documented difference is the intended
  design. The rate-limit leg is proven for every registered route
  (exposure_ratelimit_test.go); the CORS leg's disposition is the owner's
  (recorded in the owner batch's queue).
- [x] 3. HOST-ONLY clone reconciliation items above
  — **RECONCILED 2026-12-09**: canonical clones designated (Epsilon =
  `/mnt/data/git/rad-gateway` @ main; template @ main, both synced); Epsilon
  52→7 worktrees (the six dirty gw-review-* review-integration worktrees
  retained as the working set) + 33→20 branches (10 zero-ahead + 3
  patch-equivalent pruned; the 46 unique patches inventoried as merge
  candidates for the gateway closeout); template 18→1 worktrees + 7→1
  branches (the digest branch's supersession proven — identical NEXT-id set,
  the cpofopencode gitignore lines superseded); the sibling codename projects
  inventoried (the codename mapping lives in the digest source). Per-item
  dispositions for all 17 NEXT ids recorded. See [evidence/2026-12-09-clone-reconciliation.md](evidence/2026-12-09-clone-reconciliation.md)
- [x] 4. NEXT-561 scan-exclusions manifest and gate (scripts/check_scan_exclusions.py, .guardrails/scan-exclusions.json). Assumption: the exclusions are the .gitleaks.toml [allowlist].paths patterns; the manifest names gitleaks as the owning scan.
