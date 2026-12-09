# Digest follow-ups (hit list), agent-guardrails-template, 2026-12-07

Source: repo-developement digests/backlog/BACKLOG.md (4a0f5c4), items mapped to Project Epsilon.
Assumption A1: backlog ids are not edited; closure is recorded here and in the tracker Sheet.

| Item | Disposition | Evidence |
|---|---|---|
| NEXT-407 | PARTIAL | mcp-server/internal/web/exposure_ratelimit_test.go proves, for every registered route, that RateLimitMiddleware skips exactly the routes the exposure registry calls public (a deny-all limiter is injected through a new RateAllower interface; *cache.DistributedRateLimiter still satisfies it). The auth leg already existed (TestExposureRegistryIsTheSingleSkipSource). CORS is NOT a registry reader: it is global and driven by CORS_ALLOWED_ORIGINS, with route awareness only in declaredPreflightOnly. The item's "all three read one registry" is therefore not true by design and stays a decision for the owner. A mutation of the limiter skip rule turns the new test red. |
| NEXT-212, 288, 390, 419, 446, 456, 463, 475, 482, 491, 502, 518, 564, 570, 599, 682, 703 | HOST-ONLY | Local clone and branch reconciliation on the user001 hosts. |
