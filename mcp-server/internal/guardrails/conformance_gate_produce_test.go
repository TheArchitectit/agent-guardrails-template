// spec: PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-04
package guardrails

// RUN-06 behavioral tests — conformance report PRODUCTION: the real
// harnesses, the binding identity, and the immutable-retention replay path.
// Split out of the store+gate test file to stay within the 600-line
// test-file limit.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// === Task 1: content-addressed, immutable, retained reports ===

func TestProduceReleaseConformanceReport_RetainsBoundEnvelope(t *testing.T) {
	inputs, pipeline, filter := gateTestInputs(t)
	store := NewReportStore(filepath.Join(t.TempDir(), "reports"))

	env := produceTestReport(t, inputs, pipeline, filter, store)

	// Every binding field is present and content-addressed.
	if err := env.Identity.Validate(); err != nil {
		t.Fatalf("identity incomplete: %v", err)
	}
	wantCorpus, _ := ConformanceCorpusVersion(inputs.InjectionCorpus, inputs.SemanticCorpus)
	if env.Identity.CorpusVersion != wantCorpus {
		t.Errorf("corpus version not content-addressed: %q != %q", env.Identity.CorpusVersion, wantCorpus)
	}
	if env.IdentityDigest == "" || env.ReportDigest == "" {
		t.Fatalf("digests not computed: %+v", env)
	}
	if !strings.HasPrefix(env.IdentityDigest, "sha256:") || !strings.HasPrefix(env.ReportDigest, "sha256:") {
		t.Errorf("digests must be sha256-prefixed: %q %q", env.IdentityDigest, env.ReportDigest)
	}

	// The retained artifact exists under the identity digest and loads back
	// with its digest verified.
	path := filepath.Join(store.Dir(), strings.Replace(env.IdentityDigest, "sha256:", "sha256_", 1)+".json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("retained report missing at %s: %v", path, err)
	}
	identity := gateTestIdentity(t, inputs)
	loaded, err := store.Load(identity)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.ReportDigest != env.ReportDigest || loaded.IdentityDigest != env.IdentityDigest {
		t.Errorf("retrieved envelope does not match the produced one")
	}
	if !loaded.Payload.Injection.Passed || !loaded.Payload.Semantic.Passed {
		t.Errorf("default corpora should pass both harnesses: inj=%v sem=%v",
			loaded.Payload.Injection.Failures, loaded.Payload.Semantic.Failures)
	}
}

// === Producer honesty ===

func TestProduceReleaseConformanceReport_ExistingIdentityReturnsRetained(t *testing.T) {
	inputs, pipeline, filter := gateTestInputs(t)
	store := NewReportStore(filepath.Join(t.TempDir(), "reports"))

	first, pre, err := ProduceReleaseConformanceReport(context.Background(), pipeline, filter, inputs, store)
	if err != nil {
		t.Fatalf("first production: %v", err)
	}
	if pre {
		t.Fatal("first production should retain, not find an existing report")
	}
	second, pre2, err := ProduceReleaseConformanceReport(context.Background(), pipeline, filter, inputs, store)
	if err != nil {
		t.Fatalf("second production: %v", err)
	}
	if !pre2 {
		t.Fatal("second production for the same identity must report the existing retention")
	}
	if second.ReportDigest != first.ReportDigest {
		t.Fatal("the retained report must be the one returned, not a fresh one")
	}
}

func TestProduceReleaseConformanceReport_RejectsIncompleteInputs(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ConformanceReportInputs)
	}{
		{"no candidate", func(i *ConformanceReportInputs) { i.Candidate = "" }},
		{"no source revision", func(i *ConformanceReportInputs) { i.SourceRevision = "" }},
		{"no classifier version", func(i *ConformanceReportInputs) { i.ClassifierVersion = "" }},
		{"no policy digest", func(i *ConformanceReportInputs) { i.PolicyDigest = "" }},
		{"empty injection corpus", func(i *ConformanceReportInputs) { i.InjectionCorpus = nil }},
		{"empty semantic corpus", func(i *ConformanceReportInputs) { i.SemanticCorpus = nil }},
		{"no injection thresholds", func(i *ConformanceReportInputs) { i.InjectionPolicy.CategoryThresholds = nil }},
		{"non-positive semantic budgets", func(i *ConformanceReportInputs) { i.SemanticPolicy.MaxFalsePositiveRate = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inputs, pipeline, filter := gateTestInputs(t)
			tc.mutate(&inputs)
			store := NewReportStore(filepath.Join(t.TempDir(), "reports"))
			if _, _, err := ProduceReleaseConformanceReport(context.Background(), pipeline, filter, inputs, store); err == nil {
				t.Fatalf("expected production to refuse %s", tc.name)
			}
		})
	}

	t.Run("declared classifier version disagrees with the active backend", func(t *testing.T) {
		inputs, pipeline, filter := gateTestInputs(t)
		inputs.ClassifierVersion = "reference-s1-s15@9.9.9"
		store := NewReportStore(filepath.Join(t.TempDir(), "reports"))
		if _, _, err := ProduceReleaseConformanceReport(context.Background(), pipeline, filter, inputs, store); err == nil {
			t.Fatal("expected production to refuse a declared version the backend does not run")
		}
	})
}
