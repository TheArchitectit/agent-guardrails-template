## MODIFIED Requirements

### Requirement: auditable redaction
<!-- id: SEMANTIC-FILTERING-EVIDENCE-AND-CONFORMANCE-01 -->

When policy action is redact, the runtime SHALL remove the offending span before returning content, record a digest of the removed span, category, and triggered rule in the evidence envelope, and SHALL NOT store raw sensitive content in the ledger. A runtime that cannot remove spans or produce that evidence SHALL fail closed and SHALL NOT report redaction as exercised.

#### Scenario: credential redacted from tool output

- **GIVEN** tool output containing a credential pattern or classified secret
- **WHEN** a supported redaction rule runs
- **THEN** the agent receives the output with the declared span removed and disclosure, and the envelope contains its digest, category, and rule without the secret in the ledger

#### Scenario: redaction action unsupported

- **GIVEN** a policy selects redaction but the configured runtime lacks span-removal support
- **WHEN** the policy loads or the decision is evaluated
- **THEN** evaluation fails closed and does not claim redaction was exercised

