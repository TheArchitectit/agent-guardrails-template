# TPL-45 — policy pack activation evidence (2026-12-09)

**Requirement ids:** `tpl-45-policy-pack-runtime`

**Executed:** 2026-12-09 (the lead, direct) · **Host:** lab-host-4 (the drill) +
the workstation (the manager-level fixtures) · **Suite:** the Tpl45 battery
(`mcp-server/internal/guardrails/tpl45_activation_test.go` — 7 tests, all
pass) + the isolated-server drill.

## 1.1 — the fixtures (disposable, ephemeral keys)

The fixture builder (the package's helpers): pack (`core/test.pack.json` —
rule `core.test.rule`, law law1, blocking enforcement, tool
`guardrail_verify_file_read`) + the matching lock (LOCK.json) + the
**ephemeral ed25519 test signing key** + the out-of-band trusted key set
(`trusted-keys.json`) + the detached signature. The emitter test
(`TestTpl45_EmitServerDrillFixture`, gated on `TPL45_FIXTURE_DIR`)
materializes the tree for the server drill. Source revision: `f40de94`;
the production-signing keys are never used; no signature validity is labeled
as policy approval (the workflow follow-up).

**Deployment findings (recorded):** the trust file is a secret source
(R17-06) — mode **0600** required; the distroless nonroot runtime (65532)
requires the **65532 ownership** (the same gauntlet as the tpl53 registry
file); the rootless-port reservation from a failed run held the drill port
(orphaned rootlessport — the drill moved ports).

## 1.2 — the manager-level candidate atomicity

| Test | Result |
|---|---|
| `TestTpl45_ValidCandidateActivatesAndRecordsTheDigest` | **PASS** — the valid candidate activates; the effective digest `sha256:fe9c8cf4128854d3aed5e8d9df7778e3d2800e4ae20b796449e5b4c9659470fe` is recorded; the set is active; rules + pack records carried |
| `TestTpl45_TamperedCandidateLeavesThePriorSetInForce` | **PASS** — the tampered candidate (a flipped body byte) is refused; **the prior active set and digest remain in force** (manager-level behavior) |

**Labeled manager-level**: these two prove the manager's candidate
atomicity — the server-startup evidence below is kept distinct.

## 2.1 — the production-startup activation (lab-host-4)

The isolated server (`guardrail-mcp:tpl53-drill` image, distroless nonroot,
local profile + the isolated-local-bridge attestation) through the
production configuration path: `POLICY_PACKS_DIR=/packs` +
`POLICY_PACK_TRUSTED_KEYS_FILE=/packs/trusted-keys.json` (the out-of-band
ephemeral trust key) over the drill postgres/redis.

Startup log: `policy pack signature verification enabled, trusted_keys: 1`
→ **`active policy set, dir: /packs, effective_digest:
sha256:fe9c8cf4128854d3…`** → READY.

```json
{
  "signer_key_id": "ed25519:50a38d861d53c2098cc48587d47167c56d610ac6a17ccbc3dc676cf35c30f678",
  "lock_effective_digest": "sha256:fe9c8cf4128854d3aed5e8d9df7778e3d2800e4ae20b796449e5b4c9659470fe",
  "pack_digest": "sha256:05341b214f061e70a9a14f9eb3135b423ee680856cb901d04b707ac9a5dc5c93",
  "server_effective_digest": "sha256:fe9c8cf4128854d3aed5e8d9df7778e3d2800e4ae20b796449e5b4c9659470fe",
  "rule_attribution": {"rule": "core.test.rule", "tool": "guardrail_verify_file_read", "enforcement": "blocking"},
  "policy_check_endpoint": {"route": "POST /api/v1/policy/check", "response": {"passed": true, "rules_evaluated": 0}},
  "source_revision": "f40de94"
}
```

## 2.2 — the production-startup controls (lab-host-4)

| Control | Modification | Observed diagnostic |
|---|---|---|
| Unusable trust configuration (unreadable) | the trust file 0644 + ci-user-owned (pre-chown) | `policy pack trusted key set is unusable; refusing to verify packs` — the server stays READY with the error state (no pack verifies) |
| Unusable trust configuration (corrupt key material) | the trusted public key's first base64 character flipped | `trusted key set is unusable; refusing to verify packs` (the key set refuses at load) |
| Changed pack bytes | `test`→`tast` in the pack body (not re-signed) | `policy pack set failed to resolve; no pack is active` |
| Invalid signature | a byte appended to the `.sig` | `policy pack set failed to resolve; no pack is active` |
| Unknown signing key (manager-level) | the pack signed under a stranger key; the trust set names the fixture's key | `TestTpl45_Control_UnknownSigningKey` — resolution refuses |

**No bad candidate activates** — every control leaves no active set (or the
error state) with the diagnostic captured. The restore: the pristine tree
restored → `active policy set, effective_digest: sha256:fe9c8cf4…` → READY
(the active set returns with the valid tree).

## 2.3 — the independent comparison

The runtime observations match the exact lock, trust set and configuration:
the **server's effective digest == the lock's effective_digest == the
manager-level test digest** (`sha256:fe9c8cf4…` — the same tree, the same
resolution). The signer key id, the pack digest and the rule attribution
record above. **No hot-reload claim** (the controls ran across restarts —
the reload path is the source-reload mechanism, not claimed here) and **no
semantic-approval claim** (signature validity is not policy approval — the
workflow follow-up).

## 2.4 — the redacted machine-readable evidence

The JSON block above (signer key id, digests, attribution, endpoint,
revision) — no private keys (the ephemeral private half stays in the test
process), no raw credentials, no policy secrets. The violation-log/digest
records carry references, not payloads.

## The teardown

tpl45-drill + tpl53-pg + tpl53-redis removed; tpl53-drill-net removed; zero
tpl45/tpl53 containers remain on lab-host-4. The pristine fixture tree is kept
(`/home/ci-user/tpl45-fixture-pristine`) for requalification.

## The suite

`go test ./internal/guardrails/ -run Tpl45 -count=1` — **7/7 pass** (the two
atomicity tests, the four control tests, the emitter). The guardrails
package suite runs with them (no regressions).