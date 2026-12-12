## MODIFIED Requirements

### Requirement: exact assembly-to-runtime binding
<!-- id: ASSEMBLY-RUNTIME-EVIDENCE-01 -->

Every runtime conformance claim for an assembled MCP deployment SHALL identify the immutable assembly selection, selected MCP build digest, active policy digest, and runtime profile, and SHALL report the build and policy identities observed by the checks. A passing binding SHALL require exact equality between selected and observed identities; missing or mismatching values SHALL be incomplete or failed, never a pass.

#### Scenario: selected inputs match runtime observation

- **GIVEN** an assembly selecting an MCP build and policy digest
- **WHEN** runtime checks execute and observe those same identities
- **THEN** the evidence binds the checks to that assembly and records the exact identities and outcomes

#### Scenario: runtime observes a different build or policy

- **GIVEN** an assembly selecting an MCP build or policy digest that differs from the runtime observation
- **WHEN** the evidence binding is evaluated
- **THEN** the binding is rejected as incomplete or failed and no passing conformance claim is emitted

