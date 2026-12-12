# Assembly Runtime Evidence

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Bind selected assembly inputs to the runtime checks that exercise them.

## Requirements

### Requirement: exact assembly-to-runtime binding
<!-- id: ASSEMBLY-RUNTIME-EVIDENCE-01 -->

Every runtime conformance claim for an assembled MCP deployment SHALL identify the immutable assembly selection, selected MCP build digest, active policy digest, and runtime profile. Runtime evidence SHALL report the build and policy identities observed by the checks. A passing binding SHALL require exact equality between selected and observed identities; missing or mismatching values SHALL result in incomplete or failed evidence and SHALL NOT be reported as a pass.

#### Scenario: selected inputs match runtime observation

- **GIVEN** an assembly selecting an MCP build and policy digest
- **WHEN** runtime checks execute and observe those same identities
- **THEN** the evidence binds the checks to that assembly and records the exact identities and outcomes

#### Scenario: runtime observes a different build or policy

- **GIVEN** an assembly selecting an MCP build or policy digest that differs from the runtime observation
- **WHEN** the evidence binding is evaluated
- **THEN** the binding is rejected as incomplete or failed and no passing conformance claim is emitted

### Requirement: bounded binding fixtures
<!-- id: ASSEMBLY-RUNTIME-EVIDENCE-02 -->

Assembly-to-runtime binding SHALL be verified with an authorized matching fixture and a controlled mismatch fixture. Evidence SHALL identify the fixture scope and SHALL NOT imply acceptance by an external consumer or a deployed transport path.

#### Scenario: local binding fixtures complete

- **GIVEN** authorized matching and mismatch fixtures for the selected assembly
- **WHEN** the binding checks run
- **THEN** the matching fixture passes, the mismatch fixture is rejected, and the report limits its claim to the exercised runtime evidence path

## Requirement Closure

Published 2026-12-04 from
[`changes/archive/2026-12-09-bind-assembly-to-runtime-evidence/specs/assembly-runtime-evidence/spec.md`](../../changes/archive/2026-12-09-bind-assembly-to-runtime-evidence/specs/assembly-runtime-evidence/spec.md);
rows verified against the tree in the 2026-12-04 closure pass.

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `exact assembly-to-runtime binding` | **EXERCISED** | No binding implementation recorded; TPL-36 tasks unchecked | Pending: exact-match and mismatch fixture runs (tasks 1–3) — bindAssemblyToRuntime (2026-12-09): the Manifest/Observation BuildDigest + the bundle's BuildBinding/BuildBindingReason; matched/mismatch/missing; the binding rejects on mismatch or missing identity (the recorded axis; the verdict derivation unaffected) |
| `bounded binding fixtures` | **EXERCISED** | No fixture suite recorded | Pending: authorized matching/mismatch fixtures (task 3) — the six tpl36 fixtures (exact match, controlled mismatch, the two missing identities, no-observer, the recorded axis) — all green; the controlplane suite green (2026-12-09) |
