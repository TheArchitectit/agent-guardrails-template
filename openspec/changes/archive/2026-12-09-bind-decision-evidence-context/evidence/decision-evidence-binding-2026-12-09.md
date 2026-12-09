# RUN-04 — decision-evidence context binding (2026-12-09)

**Executed:** 2026-12-09 (the lead, direct) · **Implementation:**
`internal/evidence/` + `internal/mcp/evidence_wiring.go` + the two call
sites · **Tests:** 5 new (the evidence + mcp packages fully green).

## Task 1 — the envelope binds the active context

**The policy digest — the active binding** (was a fixed identity string):
`evidencePolicyDigest` is now the server's **active** binding — the
policy-pack **effective digest** when a pack set is active
(`policyPacks.Active().EffectiveDigest()`), else the engine's injection-policy
identity (the fallback, recorded). The envelope's `policy_digest` +
`evidence_manifest_digest` carry it.

**The classifier identity + version**: the envelope carries
`classifier_id` (`guardrail-mcp/injection-classifier`) +
`classifier_version` (the server version — the rule set ships with it).

**Category, outcome, subject**: the envelope carries the detection `category`
(the caller supplies it — the detect path joins the result's categories; the
scan path names `text_batch`); the outcome + reason_code + subject_digest were
already bound (the builder "never invents an outcome").

**Reader compatibility**: the new fields are `omitempty` — historical
envelopes parse unchanged; the completeness report distinguishes absent
fields from verified ones.

## Task 2 — the explicit signature state

- **The signed record**: `signedEvidence{signed: true, envelope, signature,
  key_id}` — the envelope carries `signature_state: "signed"`.
- **The unsigned record**: the no-signer path (`unsignedEvidence`) —
  `signed: false` + `signature_state: "unsigned"` + the verdict context
  (category, outcome, reason_code) + the reason ("no instance signing key
  configured (EVIDENCE_PRIVATE_KEY)…") + the verification hint — **the
  unsigned record carries its context and says so**; it is scoped to the
  fields it actually proves and is never described as sealed.
- The tests: `TestRun04SignedEnvelopeBindsTheContext` (the signed envelope
  carries category/classifier/signature_state/policy_digest) +
  `TestRun04UnsignedRecordCarriesItsContext` (the unsigned record carries
  signature_state/category/outcome/reason_code).

## Task 3 — the offline verification + the legacy records

**The offline verification**: `POST /api/evidence/verify` →
`Verifier.Verify(env, detachedSignature, payload, transportAuthenticated,
policy)` — the staged verification (transport → integrity → producer →
policy) over the artifact; the existing battery proves it
(`TestSignedArtifactVerifiesAndSignatureIsDetached`,
`TestTamperedEvidenceFailsVerification`, `TestStagesAreDistinguishable`,
`TestRevokedProducerKeyIsRejected`, `TestFreshnessAndReplay`,
`TestDirectionAndAudienceAreEnforced` — all green with the change).

**The completeness axis** (new): the Verdict carries `completeness` +
`missing_fields` — `completenessOf(env)` inspects the binding fields
(category, classifier_id, classifier_version, signature_state,
policy_digest). A **legacy envelope** (pre-binding) reports
`incomplete-legacy` with the missing fields listed — **the verification
stages are unaffected** (a verified signature over a legacy record is still
a verified signature); the completeness report is the separate axis that
keeps missing fields from being described as verified. Tests:
`TestRun04LegacyRecordReportsIncomplete` (the genuine artifact verifies AND
reports incomplete-legacy with the four missing fields) +
`TestRun04BoundRecordReportsComplete` (the bound envelope reports complete,
no missing fields) + `TestRun04CompletenessOfNilEnvelope`.

## The suites

- `go test ./internal/evidence/` — **ok** (the existing battery + the 3
  completeness tests).
- `go test ./internal/mcp/` — **ok** (the existing evidence-wiring battery +
  the 2 binding tests).