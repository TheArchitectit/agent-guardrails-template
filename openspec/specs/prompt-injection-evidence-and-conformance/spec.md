# Prompt Injection Evidence and Conformance

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Bind every prompt-injection mediation decision to a verifiable evidence envelope, test detection across the six adversarial categories, and bound false positives on benign structured inputs.

## Requirements

### Requirement: per-decision evidence
<!-- id: PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-01 -->

Every classification and mediation decision SHALL emit an envelope binding the subject, active policy or bundle digest, classifier identity and version, category, outcome, and signature state. A sealed or verifiable decision SHALL have a signature a downstream verifier can validate against active trust configuration. Unsigned or incomplete records SHALL be identified and SHALL NOT be claimed to satisfy the sealed evidence contract.

#### Scenario: blocked injection attempt

- **GIVEN** an input classified as suspected prompt injection and blocked by policy
- **WHEN** the mediation decision completes
- **THEN** an envelope records the subject, active policy digest, classifier identity/version, category, outcome, and verifiable signature state

#### Scenario: unsigned evidence

- **GIVEN** evidence emitted without a configured signer or with required decision fields absent
- **WHEN** a downstream gate evaluates the record
- **THEN** it identifies the missing signature or fields and does not treat the record as satisfying the sealed evidence contract

### Requirement: adversarial conformance corpus
<!-- id: PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-02 -->

No prompt-injection defense capability SHALL be labeled verified without passing the versioned adversarial conformance corpus at or above the declared per-category bar, with all misses recorded as findings. A required release gate SHALL block verified promotion when the report is missing, stale, incomplete, or failing.

#### Scenario: release gate evaluation

- **GIVEN** a candidate release and the current adversarial corpus covering the declared categories
- **WHEN** the required release gate evaluates the version-bound report
- **THEN** it publishes per-category results and missed fixtures, and blocks verified promotion if the report is absent, stale, incomplete, or below a bar

### Requirement: benign-corpus false-positive budget
<!-- id: PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-03 -->

Conformance SHALL evaluate a benign corpus alongside the adversarial corpus and enforce the declared false-positive budget. A missing, stale, or over-budget result SHALL block verified promotion.

#### Scenario: tuning tightens classifier past budget

- **GIVEN** a bundle change that increases sensitivity
- **WHEN** the required release gate evaluates conformance against the benign corpus
- **THEN** an exceeded false-positive budget blocks verified promotion and the report records the measured rate

### Requirement: immutable conformance report retention
<!-- id: PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-04 -->

Reports used for verified promotion SHALL be retained as immutable, content-addressed artifacts bound to candidate, source revision, corpus, classifier/configuration, policy, and applicable runtime. Their digests SHALL be recorded and verified on retrieval; existing reports SHALL NOT be overwritten for the same identity.

#### Scenario: retained report integrity

- **GIVEN** a release candidate with a retained report and recorded content digest
- **WHEN** the release gate retrieves the report for promotion
- **THEN** it verifies the digest and blocks promotion if the report is missing, altered, or unavailable

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-01` (per-decision evidence) | **EXERCISED** | `mcp-server/internal/mcp/evidence_wiring.go`, `mcp-server/internal/evidence/evidence.go` | `mcp-server/internal/mcp/evidence_test.go`, `mcp-server/internal/mcp/tools_injection_test.go` |
| `PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-02` (adversarial conformance corpus) | **EXERCISED** | `mcp-server/internal/guardrails/injection_conformance.go`, `config/blocklists/injection-patterns.txt` | `mcp-server/internal/guardrails/injection_conformance_test.go`, `mcp-server/internal/guardrails/injection_spec01_defaults_test.go` |
| `PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-03` (benign-corpus false-positive budget) | **EXERCISED** | `mcp-server/internal/guardrails/injection_detection.go` | `mcp-server/internal/guardrails/injection_l2_bounded_score_test.go` |
| `PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-04` (immutable conformance report retention) | **EXERCISED** | `mcp-server/internal/mcp/evidence_wiring.go`, `mcp-server/internal/guardrails/conformance_gate_produce.go` | `mcp-server/internal/guardrails/conformance_gate_produce_test.go`, `mcp-server/internal/mcp/evidence_test.go` |
