// spec: ASSEMBLY-RUNTIME-EVIDENCE-01, ASSEMBLY-RUNTIME-EVIDENCE-02
// TPL-36 — the assembly-to-runtime binding fixtures: the exact match, the
// controlled mismatch, and the missing identities. The binding is the
// bundle's own recorded axis (Spec 08's verdict derivation is unaffected;
// the transport separation: the control-plane evaluation is not an external
// consumer's transport acceptance).
package controlplane

import (
	"strings"
	"testing"
)

func tpl36Observer(build string) ObserverFunc {
	return func(c Component) Observation {
		return Observation{
			ComponentID: c.ID,
			State:       StateExercised,
			Detail:      "tpl36 fixture observation",
			BuildDigest: build,
		}
	}
}

func TestTpl36ExactMatchBinds(t *testing.T) {
	m := validManifest()
	m.BuildDigest = digest("build-x")

	b, err := Evaluate(EvaluateRequest{
		Manifest:      m,
		Observer:      tpl36Observer(digest("build-x")),
		SubjectDigest: digest("e"),
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if b.BuildBinding != "matched" {
		t.Fatalf("binding: got %q (reason %q)", b.BuildBinding, b.BuildBindingReason)
	}
	if b.BuildDigest != digest("build-x") {
		t.Fatalf("bundle build digest: %q", b.BuildDigest)
	}
	if b.BuildBindingReason != "" {
		t.Fatalf("matched binding carries a reason: %q", b.BuildBindingReason)
	}
}

func TestTpl36ControlledMismatchRejectsTheBinding(t *testing.T) {
	m := validManifest()
	m.BuildDigest = digest("build-x")

	b, err := Evaluate(EvaluateRequest{
		Manifest:      m,
		Observer:      tpl36Observer(digest("build-y")),
		SubjectDigest: digest("e"),
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if b.BuildBinding != "mismatch" {
		t.Fatalf("binding: got %q (reason %q)", b.BuildBinding, b.BuildBindingReason)
	}
	if !strings.Contains(b.BuildBindingReason, digest("build-y")) || !strings.Contains(b.BuildBindingReason, digest("build-x")) {
		t.Fatalf("the mismatch reason must name both identities: %q", b.BuildBindingReason)
	}
	// The binding is its own axis: the evaluation's stages still run (the
	// bundle is produced; the binding rejects the assembly-to-runtime claim).
	if b.BuildDigest != digest("build-x") {
		t.Fatalf("bundle build digest: %q", b.BuildDigest)
	}
}

func TestTpl36MissingAssemblyIdentityRejectsTheBinding(t *testing.T) {
	m := validManifest()
	// The assembly declares no build digest.

	b, err := Evaluate(EvaluateRequest{
		Manifest:      m,
		Observer:      tpl36Observer(digest("build-x")),
		SubjectDigest: digest("e"),
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if b.BuildBinding != "missing" {
		t.Fatalf("binding: got %q (reason %q)", b.BuildBinding, b.BuildBindingReason)
	}
	if !strings.Contains(b.BuildBindingReason, "assembly") {
		t.Fatalf("the reason must name the missing assembly identity: %q", b.BuildBindingReason)
	}
}

func TestTpl36MissingRuntimeIdentityRejectsTheBinding(t *testing.T) {
	m := validManifest()
	m.BuildDigest = digest("build-x")

	b, err := Evaluate(EvaluateRequest{
		Manifest:      m,
		Observer:      tpl36Observer(""), // no component reports a build identity
		SubjectDigest: digest("e"),
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if b.BuildBinding != "missing" {
		t.Fatalf("binding: got %q (reason %q)", b.BuildBinding, b.BuildBindingReason)
	}
	if !strings.Contains(b.BuildBindingReason, "component") {
		t.Fatalf("the reason must name the missing runtime identity: %q", b.BuildBindingReason)
	}
}

func TestTpl36NoObserverReportsMissing(t *testing.T) {
	m := validManifest()
	m.BuildDigest = digest("build-x")

	b, err := Evaluate(EvaluateRequest{
		Manifest:      m,
		SubjectDigest: digest("e"),
		Clock:         fixedClock(),
		// No observer at all.
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if b.BuildBinding != "missing" {
		t.Fatalf("binding: got %q (reason %q)", b.BuildBinding, b.BuildBindingReason)
	}
}

func TestTpl36BindingIsTheRecordedAxis(t *testing.T) {
	// The binding rides the bundle (the recorded axis) — the serialized
	// bundle carries it (reader compatibility: historical bundles lack the
	// field and decode with the zero value).
	m := validManifest()
	m.BuildDigest = digest("build-x")
	b, err := Evaluate(EvaluateRequest{
		Manifest:      m,
		Observer:      tpl36Observer(digest("build-y")),
		SubjectDigest: digest("e"),
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if b.BuildBinding == "" {
		t.Fatal("the bundle must carry the binding outcome")
	}
	// The evaluation produced a bundle (the stages ran; the binding is the
	// separate axis — Spec 08's contract preserved).
	if b.EvaluationID == "" || b.Digest == "" {
		t.Fatal("the bundle must carry its evaluation identity")
	}
}