// spec: CATEGORIES-AND-ACTIONS-02
// RUN-04 — the completeness axis: a verified signature does NOT make the
// context fields complete; a legacy envelope's missing fields are reported,
// never treated as verified.
package evidence

import (
	"testing"
	"time"
)

func TestRun04LegacyRecordReportsIncomplete(t *testing.T) {
	now := time.Date(2026, 12, 9, 6, 0, 0, 0, time.UTC)
	inst := newInstance(t, "guardrails")
	payload := []byte(`{"checks":[{"id":"L1","outcome":"pass"}]}`)
	env := baseEnvelope(inst, payload, now) // the legacy envelope — no binding fields
	sig := mustSign(t, inst, env)

	v, _ := newVerifier(t, trustFor(inst, DirectionOutbound, "devgate", now.Add(-time.Hour), now.Add(time.Hour)), now)
	verdict := v.Verify(env, sig, payload, true, nil)

	if !verdict.Verified {
		t.Fatalf("the genuine artifact should verify: stage=%s code=%s reason=%s", verdict.Stage, verdict.ReasonCode, verdict.Reason)
	}
	if verdict.Completeness != "incomplete-legacy" {
		t.Fatalf("a legacy envelope must report incomplete-legacy, got %q", verdict.Completeness)
	}
	missing := map[string]bool{}
	for _, f := range verdict.MissingFields {
		missing[f] = true
	}
	for _, want := range []string{"category", "classifier_id", "classifier_version", "signature_state"} {
		if !missing[want] {
			t.Fatalf("missing field %q not reported (got %v)", want, verdict.MissingFields)
		}
	}
}

func TestRun04BoundRecordReportsComplete(t *testing.T) {
	now := time.Date(2026, 12, 9, 6, 0, 0, 0, time.UTC)
	inst := newInstance(t, "guardrails")
	payload := []byte(`{"checks":[{"id":"L1","outcome":"pass"}]}`)
	env := baseEnvelope(inst, payload, now)
	// The RUN-04 binding fields present.
	env.Category = "injection_detected"
	env.ClassifiedBy = "guardrail-mcp/injection-classifier"
	env.ClassifiedByVer = "v3.8.20"
	env.SignatureState = "signed"
	sig := mustSign(t, inst, env)

	v, _ := newVerifier(t, trustFor(inst, DirectionOutbound, "devgate", now.Add(-time.Hour), now.Add(time.Hour)), now)
	verdict := v.Verify(env, sig, payload, true, nil)

	if !verdict.Verified {
		t.Fatalf("the genuine artifact should verify: stage=%s code=%s reason=%s", verdict.Stage, verdict.ReasonCode, verdict.Reason)
	}
	if verdict.Completeness != "complete" {
		t.Fatalf("a bound envelope must report complete, got %q (missing %v)", verdict.Completeness, verdict.MissingFields)
	}
	if len(verdict.MissingFields) != 0 {
		t.Fatalf("complete record must list no missing fields: %v", verdict.MissingFields)
	}
}

func TestRun04CompletenessOfNilEnvelope(t *testing.T) {
	complete, missing := completenessOf(nil)
	if complete != "incomplete-legacy" || len(missing) != 1 || missing[0] != "envelope" {
		t.Fatalf("nil envelope: got %q %v", complete, missing)
	}
}