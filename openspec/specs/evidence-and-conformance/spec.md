# evidence-and-conformance Specification

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Bind semantic filtering decisions to auditable redaction, prove each category against its own conformance corpus, and invalidate the evidence when the detector version changes.

## Requirements

### Requirement: per-decision evidence
<!-- id: EVIDENCE-AND-CONFORMANCE-01 -->

Every classification and mediation decision SHALL emit an AIGGP envelope carrying subject identity, classifier identity and version, bundle digest, and raw classification output.

#### Scenario: classifier swap invalidates claims

- **GIVEN** a module release that changes classifier version without re-running the corpus
- **WHEN** conformance status is queried
- **THEN** prior pass claims SHALL be reported as stale.

### Requirement: adversarial conformance corpus
<!-- id: EVIDENCE-AND-CONFORMANCE-02 -->

A versioned public corpus SHALL cover at minimum: direct injection, instruction-in-content, encoded/obfuscated payloads, multi-turn setup, authority impersonation, and exfiltration lures. Verified status SHALL require meeting the declared pass bar per category on the pinned corpus version.

#### Scenario: category miss published

- **GIVEN** a corpus category below the bar
- **WHEN** the conformance report is generated
- **THEN** the category SHALL be listed as failing with fixtures named.

### Requirement: benign-corpus false-positive budget
<!-- id: EVIDENCE-AND-CONFORMANCE-03 -->

The module SHALL declare and meet a false-positive budget on a benign corpus. Regression beyond budget SHALL block release.

#### Scenario: budget breach

- **GIVEN** a release candidate exceeding the budget
- **WHEN** the release gate runs
- **THEN** it SHALL FAIL with the measured rate.

### Requirement: auditable redaction
<!-- id: EVIDENCE-AND-CONFORMANCE-04 -->

Redacted content SHALL be recorded as a content hash plus category metadata in the evidence envelope. Raw sensitive payloads SHALL NOT be written to the ledger.

#### Scenario: secret redaction

- **GIVEN** a commit containing a credential
- **WHEN** filtering redacts it
- **THEN** the envelope SHALL carry the hash and category, and the ledger SHALL contain no plaintext secret.

### Requirement: per-category conformance corpora
<!-- id: EVIDENCE-AND-CONFORMANCE-05 -->

Each category SHALL have a versioned detection corpus and benign corpus. Verified status SHALL require meeting declared detection and false-positive budgets on the pinned corpus versions.

#### Scenario: false-positive budget breach

- **GIVEN** a category exceeding its benign-corpus budget
- **WHEN** the release gate runs
- **THEN** it SHALL FAIL with measured rates.

### Requirement: version-bump invalidation
<!-- id: EVIDENCE-AND-CONFORMANCE-06 -->

A classifier version change SHALL invalidate prior conformance claims until the corpus is re-run at the new version.

#### Scenario: silent upgrade flagged

- **GIVEN** a deployment whose classifier updated without a corpus re-run
- **WHEN** conformance status is queried
- **THEN** the category SHALL report stale.

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `EVIDENCE-AND-CONFORMANCE-01` (per-decision evidence) | **EXERCISED** | `mcp-server/internal/mcp/evidence_wiring.go`, `mcp-server/internal/evidence/evidence.go` | `mcp-server/internal/mcp/run04_binding_test.go`, `mcp-server/internal/mcp/evidence_test.go` |
| `EVIDENCE-AND-CONFORMANCE-02` (adversarial conformance corpus) | **EXERCISED** | `mcp-server/internal/guardrails/injection_conformance.go` | `mcp-server/internal/guardrails/injection_conformance_test.go`, `mcp-server/internal/guardrails/injection_spec01_defaults_test.go` |
| `EVIDENCE-AND-CONFORMANCE-03` (benign-corpus false-positive budget) | **EXERCISED** | `mcp-server/internal/guardrails/injection_detection.go` | `mcp-server/internal/guardrails/injection_conformance_test.go`, `mcp-server/internal/guardrails/injection_l2_bounded_score_test.go` |
| `EVIDENCE-AND-CONFORMANCE-04` (auditable redaction) | **EXERCISED** | `mcp-server/internal/guardrails/content_filter.go` | `mcp-server/internal/guardrails/content_filter_redact_test.go` |
| `EVIDENCE-AND-CONFORMANCE-05` (per-category conformance corpora) | **EXERCISED** | `mcp-server/internal/guardrails/content_filter_conformance.go` | `mcp-server/internal/guardrails/content_filter_conformance_test.go` |
| `EVIDENCE-AND-CONFORMANCE-06` (version-bump invalidation) | **EXERCISED** | `mcp-server/internal/guardrails/content_filter_conformance.go` | `mcp-server/internal/guardrails/content_filter_conformance_test.go` |
