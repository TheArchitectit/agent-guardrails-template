## MODIFIED Requirements

### Requirement: isolation in evidence
<!-- id: SANDBOX-CONFORMANCE-AND-EVIDENCE-02 -->

Every executed-workload envelope SHALL record declared and actual isolation, enforcing runtime identity/version, measured host capability, and whether containment was observed through the workload's completion, and its signature SHALL cover those fields and the outcome. A verifier SHALL validate that binding before accepting the run-specific claim; missing, unsigned, or unverifiable fields SHALL NOT support a successful claim.

#### Scenario: consumer verifies containment claim

- **GIVEN** an evidence envelope for a completed workload
- **WHEN** a downstream gate or auditor verifies the envelope
- **THEN** the declared and actual isolation levels, runtime identity/version, host capability, and containment-through-completion result are present and covered by a valid envelope signature

#### Scenario: workload does not complete under containment

- **GIVEN** a runtime fault or containment loss before a workload completes
- **WHEN** the execution evidence is emitted
- **THEN** the envelope records a failed or incomplete outcome, does not claim containment held through completion, and signs the fault and completion state

#### Scenario: sandbox envelope cannot be verified

- **GIVEN** an envelope with missing runtime fields, an unsigned field set, or a signature that fails verification
- **WHEN** a downstream gate evaluates the containment claim
- **THEN** it rejects the claim as incomplete or invalid and does not report evidence-backed containment

#### Scenario: only static policy checks are available

- **GIVEN** policy-plan checks with no workload executed by a supported runtime
- **WHEN** conformance results are reported
- **THEN** they are labeled as policy-plan evidence and do not claim runtime containment was exercised

