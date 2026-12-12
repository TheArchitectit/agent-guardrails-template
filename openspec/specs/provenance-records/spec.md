# provenance-records Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Attach structured provenance to external content at ingestion, keep the chain append-only, and inherit trust through every derived record.

## Requirements

### Requirement: provenance at ingestion
<!-- id: PROVENANCE-RECORDS-01 -->

Every external content input crossing a claimed mediation boundary SHALL receive provenance derived from authenticated channel facts before acceptance, or SHALL be classed unverifiable with the instrumentation gap logged. Content claims SHALL NOT modify their own class. Conformance evidence SHALL enumerate the ingress surfaces exercised; a caller-invoked scan tool SHALL NOT establish automatic coverage of other paths.

#### Scenario: self-vouching email

- **GIVEN** an email whose body claims it is from the owner
- **WHEN** provenance is assigned from channel facts
- **THEN** the body claim SHALL be ignored for classification

#### Scenario: missing provenance

- **GIVEN** content arriving through an uninstrumented path
- **WHEN** it reaches a claimed boundary
- **THEN** it SHALL be classed unverifiable and the gap SHALL be logged before the content is accepted

#### Scenario: explicit analysis tool only

- **GIVEN** a caller-invoked scan tool that tags supplied content
- **WHEN** boundary coverage is reported
- **THEN** evidence SHALL identify that tool and SHALL NOT imply automatic instrumentation of other ingress paths

### Requirement: append-only chains
<!-- id: PROVENANCE-RECORDS-02 -->

Transformations SHALL append to the chain with content digests. Modification or removal of chain entries SHALL be detectable by the verifier.

#### Scenario: substituted intermediate

- **GIVEN** a chain where one transformation output was replaced
- **WHEN** the verifier runs
- **THEN** it SHALL reject the chain naming the broken link.

### Requirement: provenance inheritance
<!-- id: PROVENANCE-RECORDS-03 -->

Derived content SHALL reference its parents and SHALL NOT exceed the minimum parent class unless an authorized, recorded transformation raises it.

#### Scenario: summary of third-party page

- **GIVEN** a summary generated from a third-party webpage
- **WHEN** the summary justifies an action
- **THEN** the action's evidence SHALL link the page's provenance, and the justification SHALL be classed third-party.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `PROVENANCE-RECORDS-01` (provenance at ingestion) | **EXERCISED** | `mcp-server/internal/guardrails/provenance.go`, `mcp-server/internal/guardrails/provenance_scan.go` | `mcp-server/internal/guardrails/provenance_test.go`, `mcp-server/internal/guardrails/provenance_chain_test.go` |
| `PROVENANCE-RECORDS-02` (append-only chains) | **EXERCISED** | `mcp-server/internal/guardrails/provenance_chain.go` | `mcp-server/internal/guardrails/provenance_chain_test.go` |
| `PROVENANCE-RECORDS-03` (provenance inheritance) | **EXERCISED** | `mcp-server/internal/guardrails/provenance_chain.go`, `mcp-server/internal/mcp/tools_indirect_injection.go` | `mcp-server/internal/guardrails/provenance_chain_test.go`, `mcp-server/internal/mcp/tools_indirect_injection_test.go` |
