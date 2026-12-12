// spec: SANDBOX-CONFORMANCE-AND-EVIDENCE-03
package guardrails

// The control for SANDBOX-CONFORMANCE-AND-EVIDENCE-03: a benign permitted and
// denied capability check is labeled as safe capability-check evidence only,
// and no path turns it into an escape-resistance claim.
//
// The cases drive RunSandboxCapabilityCheck over a measured host (the real
// record producer) and the real validation/refusal methods, so removing the
// boundary turns them red.

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCapabilityCheckIsLabelledSafeCapabilityCheckOnly(t *testing.T) {
	m := run01Manager(t)
	rec := RunSandboxCapabilityCheck(context.Background(), m, LevelL1, "local-profile", "v-test", "complete")

	if rec.EvidenceClass != EvidenceClassCapabilityCheck {
		t.Fatalf("evidence class: %q, want %q", rec.EvidenceClass, EvidenceClassCapabilityCheck)
	}
	if rec.EscapeResistanceEstablished {
		t.Fatal("a capability check recorded escape resistance as established")
	}
	if err := rec.ValidateEvidenceClass(); err != nil {
		t.Fatalf("the record the producer emits does not validate: %v", err)
	}
	// The scenario: the permitted operation succeeds and the denied operation
	// is blocked, and BOTH results are labeled capability-check evidence only.
	if rec.PermittedResult != "succeeds" {
		t.Fatalf("permitted result: %q", rec.PermittedResult)
	}
	if !strings.Contains(rec.DeniedResult, "blocked") {
		t.Fatalf("denied result: %q", rec.DeniedResult)
	}
	if rec.SandboxCapabilityCheckLabel() != "safe capability-check evidence only" {
		t.Fatalf("label: %q", rec.SandboxCapabilityCheckLabel())
	}
}

func TestCapabilityCheckRecordClaimingEscapeResistanceIsRefused(t *testing.T) {
	m := run01Manager(t)
	rec := RunSandboxCapabilityCheck(context.Background(), m, LevelL1, "local-profile", "v-test", "complete")

	// The two ways a hand-built or edited record could over-claim.
	cls := rec
	cls.EvidenceClass = "escape-resistance"
	if err := cls.ValidateEvidenceClass(); !errors.Is(err, ErrEscapeResistanceNotEstablished) {
		t.Fatalf("an escape-resistance evidence class was accepted: %v", err)
	}

	flag := rec
	flag.EscapeResistanceEstablished = true
	if err := flag.ValidateEvidenceClass(); !errors.Is(err, ErrEscapeResistanceNotEstablished) {
		t.Fatalf("a record claiming escape_resistance_established was accepted: %v", err)
	}
}

func TestAssertEscapeResistanceAlwaysRefusesAndNamesTheAlternative(t *testing.T) {
	m := run01Manager(t)
	rec := RunSandboxCapabilityCheck(context.Background(), m, LevelL1, "local-profile", "v-test", "complete")

	err := rec.AssertEscapeResistance()
	if err == nil {
		t.Fatal("a capability check answered an escape-resistance request with nil")
	}
	if !errors.Is(err, ErrEscapeResistanceNotEstablished) {
		t.Fatalf("the refusal is not the boundary error: %v", err)
	}
	for _, want := range []string{"escape-fixture conformance", "local-profile", "L1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not name %q, so a reader cannot tell what the run did "+
				"or what would be needed: %v", want, err)
		}
	}
}
