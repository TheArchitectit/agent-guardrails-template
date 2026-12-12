// spec: tpl-47-compliance-live-probes
package guardrails

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestComplianceMapper_CheckRequirement(t *testing.T) {
	// Use the actual JSON file for testing
	mapper, err := NewComplianceMapper("compliance_requirements.json")
	if err != nil {
		t.Fatalf("failed to create mapper: %v", err)
	}

	tests := []struct {
		name       string
		framework  string
		reqID      string
		wantCompl  bool
		wantGaps   int
	}{
		{"Full compliance", "eu_ai_act", "art_12", true, 0},
		{"Partial compliance", "eu_ai_act", "art_9", false, 0},
		{"Gap compliance", "eu_ai_act", "art_50", false, 1},
		{"Invalid framework", "unknown", "art_12", false, 1},
		{"Invalid req", "eu_ai_act", "unknown", false, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			compliant, _, gaps := mapper.CheckRequirement(tc.framework, tc.reqID)
			if compliant != tc.wantCompl {
				t.Errorf("compliant = %v, want %v", compliant, tc.wantCompl)
			}
			if len(gaps) != tc.wantGaps {
				t.Errorf("gaps = %d, want %d", len(gaps), tc.wantGaps)
			}
		})
	}
}

func TestComplianceReporter_GenerateReport(t *testing.T) {
	mapper, err := NewComplianceMapper("compliance_requirements.json")
	if err != nil {
		t.Fatalf("NewComplianceMapper failed: %v", err)
	}
	reporter := NewComplianceReporter(mapper, slog.Default())

	ctx := context.Background()
	report, err := reporter.GenerateReport(ctx, "eu_ai_act", FormatJSON)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	if report.Framework != "eu_ai_act" {
		t.Errorf("expected framework eu_ai_act, got %s", report.Framework)
	}

	if report.OverallScore <= 0 || report.OverallScore > 100 {
		t.Errorf("invalid overall score: %.2f", report.OverallScore)
	}

	// Honesty guard: the score restates the declared DB, so the report must
	// carry the unimplemented methodology label.
	if report.Methodology != UnimplementedMethodology {
		t.Errorf("report methodology = %q, want %q", report.Methodology, UnimplementedMethodology)
	}

	if len(report.Sections) == 0 {
		t.Error("report should have at least one section")
	}
}

// Finding #8: GenerateReport must surface dynamic gaps returned by
// CheckRequirement, not discard them.
func TestComplianceReporter_GenerateReport_SurfacesGaps(t *testing.T) {
	mapper, err := NewComplianceMapper("compliance_requirements.json")
	if err != nil {
		t.Fatalf("NewComplianceMapper failed: %v", err)
	}
	reporter := NewComplianceReporter(mapper, slog.Default())

	ctx := context.Background()
	report, err := reporter.GenerateReport(ctx, "eu_ai_act", FormatJSON)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	// art_50 is statically declared as a gap and should appear in CriticalGaps.
	foundArt50 := false
	for _, g := range report.CriticalGaps {
		if strings.HasPrefix(g, "art_50:") {
			foundArt50 = true
		}
	}
	if !foundArt50 {
		t.Errorf("expected art_50 in critical gaps, got %v", report.CriticalGaps)
	}
}

func TestCalculateComplianceScore(t *testing.T) {
	reqs := map[string]Requirement{
		"req1": {Title: "R1"},
		"req2": {Title: "R2"},
		"req3": {Title: "R3"},
		"req4": {Title: "R4"},
	}

	tests := []struct {
		name     string
		evidence []Evidence
		want     float64
	}{
		{"No evidence", []Evidence{}, 0.0},
		{"Partial evidence", []Evidence{
			{RequirementID: "req1"},
			{RequirementID: "req2"},
		}, 50.0},
		{"Full evidence", []Evidence{
			{RequirementID: "req1"},
			{RequirementID: "req2"},
			{RequirementID: "req3"},
			{RequirementID: "req4"},
		}, 100.0},
		{"Over-evidence", []Evidence{
			{RequirementID: "req1"},
			{RequirementID: "req1"},
			{RequirementID: "req2"},
		}, 50.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			score := CalculateComplianceScore(reqs, tc.evidence)
			if score != tc.want {
				t.Errorf("score = %.2f, want %.2f", score, tc.want)
			}
		})
	}
}

func TestEvidenceCollector_CollectEvidence(t *testing.T) {
	collector := NewEvidenceCollector(slog.Default())
	ctx := context.Background()

	queries := []string{"SELECT * FROM logs WHERE x=1", "SELECT * FROM events WHERE y=2"}
	evidence, completeness := collector.CollectEvidence(ctx, "eu_ai_act", "art_12", queries)

	if len(evidence) != len(queries) {
		t.Errorf("expected %d evidence items, got %d", len(queries), len(evidence))
	}

	// Honesty guard: evidence collection is UNIMPLEMENTED. No item may claim
	// to be verified, and completeness must not report 1.0 on a non-empty
	// query set (the previous behaviour fabricated a verified result).
	for _, e := range evidence {
		if e.Verified {
			t.Errorf("evidence must not be reported verified while unimplemented: %+v", e)
		}
	}
	if completeness != 0.0 {
		t.Errorf("expected completeness 0.0 (unimplemented, nothing verified), got %.2f", completeness)
	}

	t.Run("EmptyQueries", func(t *testing.T) {
		ev, comp := collector.CollectEvidence(ctx, "eu_ai_act", "art_12", []string{})
		if len(ev) != 0 {
			t.Errorf("expected 0 evidence, got %d", len(ev))
		}
		if comp != 0.0 {
			t.Errorf("expected completeness 0.0, got %.2f", comp)
		}
	})
}

// TestExportArtifact_RedactsProbeDetailSecrets is the retention half of the
// measured-report requirement: the artifact is written to disk and shipped, so
// credential-shaped material copied out of a probe's diagnostic must not reach
// it. The probe identity, the observation status and the requirement binding
// must survive the redaction — a report that hides which control was observed
// is not evidence either.
func TestExportArtifact_RedactsProbeDetailSecrets(t *testing.T) {
	mapper, err := NewEmbeddedComplianceMapper()
	if err != nil {
		t.Fatalf("NewEmbeddedComplianceMapper: %v", err)
	}
	reporter := NewComplianceReporter(mapper, nil)

	const secretValue = "hunter2-example-value"
	probes := ProbeSet{
		"audit_trail": func(_ context.Context) (FeatureStatus, string) {
			return FeatureActive, "events persist; DB_PASSWORD=" + secretValue
		},
	}
	art, err := reporter.GenerateMeasuredReport(context.Background(), "eu_ai_act", probes)
	if err != nil {
		t.Fatalf("GenerateMeasuredReport: %v", err)
	}

	path, err := reporter.ExportArtifact(art, t.TempDir(), FormatJSON)
	if err != nil {
		t.Fatalf("ExportArtifact: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	if bytes.Contains(data, []byte(secretValue)) {
		t.Fatalf("the retained artifact carries the probe's credential value")
	}
	if !bytes.Contains(data, []byte("[REDACTED]")) {
		t.Fatalf("the retained artifact shows no redaction marker; a removal " +
			"nobody can see is indistinguishable from an empty field")
	}
	if !bytes.Contains(data, []byte("audit_trail")) {
		t.Fatalf("the redaction removed the probe identity a reviewer needs")
	}
	if !bytes.Contains(data, []byte(`"status": "active"`)) {
		t.Fatalf("the redaction removed the observation status")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat export: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("the compliance artifact mode is %o, want 600: it names which controls are missing", perm)
	}
}

func TestComplianceReporter_ExportAndGapRecords(t *testing.T) {
	mapper, err := NewEmbeddedComplianceMapper()
	if err != nil {
		t.Fatalf("NewEmbeddedComplianceMapper: %v", err)
	}
	reporter := NewComplianceReporter(mapper, slog.Default())
	probes := ProbeSet{
		"audit_logging": func(_ context.Context) (FeatureStatus, string) {
			return FeatureActive, "audit active"
		},
	}
	art, err := reporter.GenerateMeasuredReport(context.Background(), "eu_ai_act", probes)
	if err != nil {
		t.Fatalf("GenerateMeasuredReport: %v", err)
	}
	if len(art.GapRecords) == 0 {
		t.Fatal("expected structured compliance_gaps records on partial probe coverage")
	}

	tmpDir := t.TempDir()
	jsonPath, err := reporter.ExportArtifact(art, tmpDir, FormatJSON)
	if err != nil {
		t.Fatalf("ExportArtifact JSON: %v", err)
	}
	if !strings.HasSuffix(jsonPath, ".json") {
		t.Fatalf("expected .json export path, got %q", jsonPath)
	}
	mdPath, err := reporter.ExportArtifact(art, tmpDir, FormatMarkdown)
	if err != nil {
		t.Fatalf("ExportArtifact Markdown: %v", err)
	}
	if !strings.HasSuffix(mdPath, ".markdown") && !strings.HasSuffix(mdPath, ".md") {
		t.Fatalf("expected markdown export path, got %q", mdPath)
	}
}

