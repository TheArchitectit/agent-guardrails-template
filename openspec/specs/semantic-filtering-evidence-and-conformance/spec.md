# Semantic Filtering Evidence and Conformance

Status: OPEN (requirement ids assigned 2026-12-12; the EXERCISED closure cells predate the ids and are not yet bound to them — see openspec/state-ledger.jsonl)

## Purpose

Ensure semantic content redaction and blocking produce auditable hashed evidence without leaking raw sensitive payloads, validate categories against conformance corpora, and invalidate stale claims when classifier or policy versions change.

## Requirements

### Requirement: auditable redaction
<!-- id: SEMANTIC-FILTERING-EVIDENCE-AND-CONFORMANCE-01 -->

When policy action is redact, the runtime SHALL remove the offending span before returning content, record a cryptographic digest of the removed span, category, and triggered rule in the evidence envelope, and never store raw sensitive content in the ledger unless explicitly policy-authorized for a restricted vault. If the configured runtime cannot perform span removal or produce the required evidence, policy loading or the decision SHALL fail closed and SHALL NOT report redaction as exercised.

#### Scenario: credential redacted from tool output

- **GIVEN** tool output containing a credential pattern or classified secret
- **WHEN** a supported redaction rule runs
- **THEN** the agent receives the output with the declared span removed and disclosure, and the envelope contains its digest, category, and rule without the secret in the ledger

#### Scenario: redaction action unsupported

- **GIVEN** a policy selects redaction but the configured runtime lacks span-removal support
- **WHEN** the policy loads or the decision is evaluated
- **THEN** evaluation fails closed and does not claim redaction was exercised

### Requirement: per-category conformance corpora
<!-- id: SEMANTIC-FILTERING-EVIDENCE-AND-CONFORMANCE-02 -->

Each shipped category SHALL have versioned, representative positive and benign negative fixtures. It SHALL declare a minimum detection rate and maximum false-positive rate. Conformance SHALL evaluate the configured classifier against both thresholds and SHALL report measured rates, versions, and missed fixtures. A reference classifier MAY validate harness mechanics but SHALL NOT be represented as production classifier performance.

#### Scenario: category misses detection bar

- **GIVEN** a category whose pinned corpus detection rate falls below its declared minimum or whose false-positive rate exceeds its declared maximum
- **WHEN** conformance runs with the configured classifier
- **THEN** that category's verified claim is withheld and the report names the failing fixtures and measured results

#### Scenario: reference classifier validates harness

- **GIVEN** conformance uses a marker-recognition reference classifier
- **WHEN** its results are reported
- **THEN** the report labels them as harness validation and does not claim production classifier performance

### Requirement: version-bump invalidation
<!-- id: SEMANTIC-FILTERING-EVIDENCE-AND-CONFORMANCE-03 -->

Incrementing a classifier or model version SHALL invalidate prior claims for affected categories until conformance runs against the new version. Release promotion SHALL require a current passing report bound to the classifier/model, bundle policy, corpus versions, and candidate. Missing, stale, or failing reports SHALL block verified promotion.

#### Scenario: model upgraded without corpus run

- **GIVEN** a bundle updates a classifier version
- **WHEN** the bundle is evaluated for release without a matching conformance report for the new version
- **THEN** the gate flags category claims as stale and blocks verified promotion

## Requirement Closure

| Requirement | Status | Implementation | Verification |
|---|---|---|---|
| `auditable redaction` | **EXERCISED** | `mcp-server/internal/guardrails/content_filter.go`, `mcp-server/internal/guardrails/content_filter_policy.go` (`ActionRedact`, `ActionBlock`), `mcp-server/internal/mcp/tools_guardrails.go` | `mcp-server/internal/mcp/secret_leak_redaction_test.go`, `mcp-server/internal/mcp/argument_privacy_test.go`, `mcp-server/internal/guardrails/content_filter_test.go` |
| `per-category conformance corpora` | **EXERCISED** | `mcp-server/internal/guardrails/content_filter_conformance.go` (`RunSemanticConformance`, `DefaultSemanticConformanceCorpus`, `ReferenceSemanticClassifier`), `mcp-server/internal/guardrails/content_filter_policy.go` | `mcp-server/internal/guardrails/content_filter_conformance_test.go`, `mcp-server/internal/guardrails/content_filter_taxonomy_test.go` |
| `version-bump invalidation` | **EXERCISED** | `mcp-server/internal/guardrails/content_filter_conformance.go` (`SemanticDriftMonitor.VerifyClaim`, `SemanticDriftMonitor.CheckDrift`), `mcp-server/internal/guardrails/policy_pack.go` | `mcp-server/internal/guardrails/content_filter_conformance_test.go`, `mcp-server/internal/guardrails/policy_pack_test.go` |
