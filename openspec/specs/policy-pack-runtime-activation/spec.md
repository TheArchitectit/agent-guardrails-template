# policy-pack-runtime-activation Specification

Status: CLOSED (EXERCISED 1)

## Purpose

Policy-pack acceptance claims must distinguish manager candidate atomicity from production startup activation, binding trust, lock, digest, and enforcement evidence at runtime.

## Requirements

### Requirement: Runtime evidence binds policy-pack trust and activation
<!-- id: tpl-45-policy-pack-runtime -->
A policy-pack acceptance claim SHALL distinguish manager candidate atomicity from production startup activation. Startup evidence SHALL bind the source, lock record, pack digest, out-of-band signer identity and result, active effective digest, and an enforcement rule ID. A valid signature SHALL NOT imply semantic approval. Missing or mismatched evidence SHALL leave the claim unverified. Hot reload is not asserted.

#### Scenario: trusted pack activates at production startup
- **GIVEN** an isolated server configured with a locked pack and out-of-band test trust key
- **WHEN** production startup activates the pack and a fixture operation reaches the policy engine
- **THEN** evidence identifies signer ID, lock/content digest, active effective digest, and the rule governing the decision without exposing key material

#### Scenario: production startup reports invalid trust or pack
- **GIVEN** the configured trust set is unusable, locked bytes changed, or the signer/signature is invalid
- **WHEN** the production startup/activation path reads the configuration
- **THEN** it reports the implemented refusal/failed/not-configured outcome, shows no untrusted digest as active, and makes no successful enforcement claim

#### Scenario: manager refuses a failed candidate without replacing active state
- **GIVEN** the `PolicyPackManager` has an active verified set and a candidate fails resolution or verification
- **WHEN** manager-level candidate activation is invoked
- **THEN** the prior active set/digest remains unchanged; this is manager-level evidence and does not claim production hot reload

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-tpl45-policy-pack-activation-evidence/specs/policy-pack-runtime-activation/spec.md`](../../changes/archive/2026-12-09-tpl45-policy-pack-activation-evidence/specs/policy-pack-runtime-activation/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `Runtime evidence binds policy-pack trust and activation` | **EXERCISED** | `PolicyPackManager` and signature tests exist per gap crosswalk; no integrated startup evidence recorded | Pending: production-startup runs + negative controls (tasks 1.1–2.4); manager-level and startup evidence must stay distinct — the Tpl45 battery (7 tests: the manager-level atomicity + the four controls + the emitter) + the lab-host-4 isolated-server drill (the active policy set: signer key_id, lock/content/effective digests matching across the manager level and the runtime; the four startup controls refusing with diagnostics; the pristine restore reactivating) (2026-12-09) |
