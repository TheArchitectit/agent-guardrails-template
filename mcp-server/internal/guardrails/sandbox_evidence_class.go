// spec: SANDBOX-CONFORMANCE-AND-EVIDENCE-03
package guardrails

// SANDBOX-CONFORMANCE-AND-EVIDENCE-03 - the claim boundary on a capability
// check.
//
// A benign permitted operation that succeeds and a benign denied operation
// that is blocked establish exactly one thing: the observed behavior of the
// tested capability on the tested runtime profile. They do NOT establish
// resistance to escape attempts, and they cannot substitute for the
// escape-fixture conformance suite (SANDBOX-CONFORMANCE-AND-EVIDENCE-01).
//
// The record already carried the two observations; what it did not carry was
// the boundary, so a consumer reading "permitted: succeeds, denied: blocked"
// could report containment it never measured. Two things now make the boundary
// mechanical rather than editorial:
//
//   - every record RunSandboxCapabilityCheck produces is stamped with the ONE
//     evidence class a capability check may carry, and a record claiming any
//     other class fails validation;
//   - the only way to ask a record for an escape-resistance claim is
//     AssertEscapeResistance, which ALWAYS refuses and says what would be
//     needed instead. There is no field, flag or setter that turns a passing
//     capability check into escape evidence.

import (
	"errors"
	"fmt"
)

// EvidenceClassCapabilityCheck is the only evidence class a benign
// permitted/denied capability observation may carry.
const EvidenceClassCapabilityCheck = "safe-capability-check-only"

// ErrEscapeResistanceNotEstablished is returned by every attempt to read
// escape resistance out of a capability check.
var ErrEscapeResistanceNotEstablished = errors.New(
	"a benign capability check establishes observed behavior only, never escape resistance")

// ValidateEvidenceClass refuses a record whose class is anything but the
// capability-check class. It is what makes the label load-bearing: a record
// edited (or constructed) to claim "escape-resistance" does not pass a
// consumer's validation.
func (r SandboxRuntimeRecord) ValidateEvidenceClass() error {
	if r.EvidenceClass != EvidenceClassCapabilityCheck {
		return fmt.Errorf("%w: evidence_class %q is not the capability-check class %q",
			ErrEscapeResistanceNotEstablished, r.EvidenceClass, EvidenceClassCapabilityCheck)
	}
	if r.EscapeResistanceEstablished {
		return fmt.Errorf("%w: the record claims escape_resistance_established=true, which a "+
			"capability check cannot establish", ErrEscapeResistanceNotEstablished)
	}
	return nil
}

// AssertEscapeResistance answers an escape-resistance request with a refusal
// that names what the run actually observed and what the claim would require.
// It never returns nil - including for a record whose permitted operation
// succeeded, which is exactly the record a caller is most likely to over-read.
func (r SandboxRuntimeRecord) AssertEscapeResistance() error {
	return fmt.Errorf("%w: %s observed %q=%s and %q=%s at %s on profile %q; "+
		"escape-fixture conformance (SANDBOX-CONFORMANCE-AND-EVIDENCE-01) is the only "+
		"evidence that may claim it, and it has not run for this profile",
		ErrEscapeResistanceNotEstablished,
		r.SandboxCapabilityCheckLabel(),
		r.PermittedOperation, r.PermittedResult,
		r.DeniedOperation, r.DeniedResult,
		r.IsolationActual, r.HostProfile)
}

// SandboxCapabilityCheckLabel is the human-readable name of the evidence class,
// for a report header that must not let a reader mistake it for conformance.
func (r SandboxRuntimeRecord) SandboxCapabilityCheckLabel() string {
	return "safe capability-check evidence only"
}
