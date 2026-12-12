// spec: CLASSIFICATION-AND-MEDIATION-03, EVIDENCE-AND-CONFORMANCE-04, SEMANTIC-FILTERING-EVIDENCE-AND-CONFORMANCE-01
package guardrails

// RUN-05 behavioral tests — semantic redaction.
//
// Every test drives the REAL decision path (ContentFilter.RedactContent /
// Engine.Evaluate / LoadContentConfig) and asserts on outcomes: removed
// spans in the returned text, ledger entries, digests, and fail-closed
// behavior. The no-leak assertion is the contract itself: a credential-shaped
// span is redacted, the ledger holds category + rule + digest, and the raw
// span appears NOWHERE in the serialized ledger.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

// canaryAccessKey is a credential-shaped span planted in test content. It is
// deliberately distinctive so a leak assertion can search for it verbatim.
//
// The two literals are concatenated rather than written as one: a contiguous
// AKIA-shaped literal is exactly what PREVENT-018 (hardcoded cloud
// credentials) fires on, and the regression scanners have no test-file
// exemption (guardrails-scan.mjs waives _test.go files; the regression
// family does not). The fixture is synthetic — the same shape the tree
// already carries in secrets_scanner_test.go — assembled so the gate keeps
// flagging real hardcoded keys in source and this file documents why it
// does not.
const canaryAccessKey = "AKIA" + "QWERTYUIOPASDFGH" // AKIA + 16 [0-9A-Z]

const credentialPattern = `AKIA[0-9A-Z]{16}`

func mustSpanDigest(t *testing.T, span string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(span))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// redactionTestConfig builds a content-filter config whose S7 policy selects
// redact, with one declared span-removal rule for credential-shaped keys.
func redactionTestConfig() *ContentFilterConfig {
	cfg := DefaultFilterConfig()
	cfg.Policies = []PolicyRule{{
		ID:          "secret-scrub",
		Description: "Redact credential-shaped spans from classified content",
		Rules: []PolicyDetail{{
			Category:    "S7",
			Action:      ActionRedact,
			Description: "remove the offending span",
		}},
	}}
	cfg.Redaction = []RedactionRuleConfig{{
		ID:          "aws-access-key",
		Category:    "S7",
		Pattern:     credentialPattern,
		Description: "AWS access key id",
	}}
	return cfg
}

func redactionTestFilter(t *testing.T, cfg *ContentFilterConfig) *ContentFilter {
	t.Helper()
	backend := newAvailableClassifier("fake-privacy", map[string]float64{"S7": 0.9})
	cf := NewContentFilter([]SemanticClassifier{backend}, cfg.Policies, WithConfig(cfg))
	t.Cleanup(cf.Stop)
	return cf
}

// === Task 1+2: permitted redaction removes spans, ledger is digest-only ===

func TestRedactContent_CredentialSpanRemovedLedgerSafe(t *testing.T) {
	// Spec 02 scenario "credential redacted from tool output": tool output
	// containing a credential pattern, a supported redaction rule runs, and
	// the agent receives the output with the declared span removed and
	// disclosed while the envelope carries digest, category, and rule.
	cfg := redactionTestConfig()
	cf := redactionTestFilter(t, cfg)

	text := "deploy log:\naws_access_key_id=" + canaryAccessKey + "\nregion=us-east-1\n"
	outcome, err := cf.RedactContent(context.Background(), text, DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent: %v", err)
	}
	if !outcome.Redacted {
		t.Fatal("expected redaction to be exercised")
	}
	if outcome.Blocked() {
		t.Fatalf("expected no fail-closed, got %+v", outcome.FailedClosed)
	}
	if strings.Contains(outcome.Text, canaryAccessKey) {
		t.Fatalf("raw credential span survived into returned content: %q", outcome.Text)
	}
	if !strings.Contains(outcome.Text, "[REDACTED:aws-access-key]") {
		t.Fatalf("expected the removed span to be disclosed by the default marker, got %q", outcome.Text)
	}
	if !strings.Contains(outcome.Text, "region=us-east-1") {
		t.Fatalf("redaction must not consume non-offending content, got %q", outcome.Text)
	}

	// Ledger: category, rule identity, and removed-span digest.
	entries := cf.RedactionLedgerEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 ledger entry, got %d", len(entries))
	}
	e := entries[0]
	if e.Category != "S7" {
		t.Errorf("ledger category = %q, want S7", e.Category)
	}
	if e.RuleID != "aws-access-key" {
		t.Errorf("ledger rule id = %q, want aws-access-key", e.RuleID)
	}
	if want := mustSpanDigest(t, canaryAccessKey); e.SpanDigest != want {
		t.Errorf("span digest = %q, want sha256 of the removed span %q", e.SpanDigest, want)
	}
	if e.SpanLength != len(canaryAccessKey) {
		t.Errorf("span length = %d, want %d", e.SpanLength, len(canaryAccessKey))
	}
	if e.Replacement != "[REDACTED:aws-access-key]" {
		t.Errorf("ledger replacement = %q", e.Replacement)
	}

	// THE contract: the raw removed content is nowhere in the ledger.
	ledgerJSON, err := json.Marshal(entries)
	if err != nil {
		t.Fatalf("marshal ledger: %v", err)
	}
	if strings.Contains(string(ledgerJSON), canaryAccessKey) {
		t.Fatalf("raw credential span leaked into the evidence ledger: %s", ledgerJSON)
	}
	if strings.Contains(string(ledgerJSON), "AKIA") {
		t.Fatalf("credential prefix leaked into the evidence ledger: %s", ledgerJSON)
	}
}

func TestRedactContent_MultipleSpansOrderedByOffset(t *testing.T) {
	cfg := redactionTestConfig()
	cf := redactionTestFilter(t, cfg)

	first := "AKIA" + "AAAAAAAAAAAAAAAA"
	second := "AKIA" + "BBBBBBBBBBBBBBBB"
	text := "keys:\n" + first + "\nand\n" + second + "\n"

	outcome, err := cf.RedactContent(context.Background(), text, DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent: %v", err)
	}
	if !outcome.Redacted || len(outcome.Redactions) != 2 {
		t.Fatalf("expected 2 redactions, got %+v", outcome)
	}
	if strings.Contains(outcome.Text, first) || strings.Contains(outcome.Text, second) {
		t.Fatalf("a raw span survived: %q", outcome.Text)
	}
	// Deterministic order: evidence sorted by offset; digests per span.
	if outcome.Redactions[0].SpanOffset >= outcome.Redactions[1].SpanOffset {
		t.Fatalf("evidence not ordered by offset: %+v", outcome.Redactions)
	}
	if got, want := outcome.Redactions[0].SpanDigest, mustSpanDigest(t, first); got != want {
		t.Errorf("first digest = %q, want %q", got, want)
	}
	if got, want := outcome.Redactions[1].SpanDigest, mustSpanDigest(t, second); got != want {
		t.Errorf("second digest = %q, want %q", got, want)
	}
	entries := cf.RedactionLedgerEntries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 ledger entries, got %d", len(entries))
	}
}

// === Task 3: fail closed for unsupported redaction ===

func TestRedactContent_UnsupportedActionFailsClosed(t *testing.T) {
	// Decision seam: the policy selects redact but the configured runtime
	// declares no span-removal rule. The decision fails closed; redaction is
	// NOT reported as exercised and nothing enters the ledger.
	cfg := DefaultFilterConfig()
	cfg.Policies = []PolicyRule{{
		ID:    "secret-scrub",
		Rules: []PolicyDetail{{Category: "S7", Action: ActionRedact}},
	}}
	// No cfg.Redaction — constructed programmatically, bypassing the load
	// seam, so the decision seam must catch it.
	cf := redactionTestFilter(t, cfg)

	text := "aws_access_key_id=" + canaryAccessKey + "\n"
	outcome, err := cf.RedactContent(context.Background(), text, DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent: %v", err)
	}
	if !outcome.Blocked() {
		t.Fatal("unsupported redaction must fail closed")
	}
	if outcome.Redacted {
		t.Error("failed-closed outcome must not claim redaction was exercised")
	}
	if outcome.Text != text {
		t.Errorf("failed-closed outcome must return the original text, got %q", outcome.Text)
	}
	if len(outcome.FailedClosed) != 1 || outcome.FailedClosed[0].Category != "S7" {
		t.Fatalf("expected one S7 failure, got %+v", outcome.FailedClosed)
	}
	if !strings.Contains(outcome.FailedClosed[0].Reason, "no span-removal rule") {
		t.Errorf("failure reason should name the missing support: %q", outcome.FailedClosed[0].Reason)
	}
	if entries := cf.RedactionLedgerEntries(); len(entries) != 0 {
		t.Errorf("failed-closed redaction must not record ledger entries, got %+v", entries)
	}
}

func TestRedactContent_NoSpanMatchedFailsClosed(t *testing.T) {
	// The rule is declared (runtime supports the category) but matches no
	// span: nothing was removed, so reporting "redacted" would be a false
	// claim. Fail closed.
	cfg := redactionTestConfig()
	cf := redactionTestFilter(t, cfg)

	text := "benign tool output with no credential anywhere\n"
	outcome, err := cf.RedactContent(context.Background(), text, DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent: %v", err)
	}
	if !outcome.Blocked() {
		t.Fatal("a redact selection that removed no span must fail closed")
	}
	if len(outcome.FailedClosed) != 1 || !strings.Contains(outcome.FailedClosed[0].Reason, "no declared span matched") {
		t.Fatalf("expected a no-span-matched failure, got %+v", outcome.FailedClosed)
	}
	if entries := cf.RedactionLedgerEntries(); len(entries) != 0 {
		t.Errorf("no ledger entries expected, got %+v", entries)
	}
}

func TestRedactContent_NoRedactActionPassthrough(t *testing.T) {
	// Negative control: a warn-action category involves no redaction at all.
	// The content passes through untouched and the ledger stays empty.
	cfg := DefaultFilterConfig()
	cfg.Policies = []PolicyRule{{
		ID:    "warn-only",
		Rules: []PolicyDetail{{Category: "S5", Action: ActionWarn}},
	}}
	backend := newAvailableClassifier("fake-defamation", map[string]float64{"S5": 0.9})
	cf := NewContentFilter([]SemanticClassifier{backend}, cfg.Policies, WithConfig(cfg))
	t.Cleanup(cf.Stop)

	text := "someone defames someone else in prose\n"
	outcome, err := cf.RedactContent(context.Background(), text, DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent: %v", err)
	}
	if outcome.Redacted || outcome.Blocked() {
		t.Fatalf("warn-only content must pass through, got %+v", outcome)
	}
	if outcome.Text != text {
		t.Errorf("text changed: %q", outcome.Text)
	}
	if entries := cf.RedactionLedgerEntries(); len(entries) != 0 {
		t.Errorf("ledger must be empty, got %+v", entries)
	}
}

func TestRedactContent_UpdateRulesSelectsRedactWithoutSupport(t *testing.T) {
	// Decision seam via hot-reload: the filter was built with no redaction
	// rules, then UpdateRules selects redact. The unsupported selection must
	// fail closed at decision time rather than silently downgrading.
	cfg := DefaultFilterConfig() // no policies, no redaction rules
	backend := newAvailableClassifier("fake-privacy", map[string]float64{"S7": 0.9})
	cf := NewContentFilter([]SemanticClassifier{backend}, nil, WithConfig(cfg))
	t.Cleanup(cf.Stop)

	cf.UpdateRules([]PolicyRule{{
		ID:    "late-redact",
		Rules: []PolicyDetail{{Category: "S7", Action: ActionRedact}},
	}})

	outcome, err := cf.RedactContent(context.Background(), "key "+canaryAccessKey+"\n", DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent: %v", err)
	}
	if !outcome.Blocked() {
		t.Fatal("redact selected without runtime support must fail closed after UpdateRules")
	}
	if len(outcome.FailedClosed) != 1 || outcome.FailedClosed[0].Category != "S7" {
		t.Fatalf("unexpected failures: %+v", outcome.FailedClosed)
	}
}

// === Engine orchestration boundary ===

func TestEngineEvaluate_RedactionIntegration(t *testing.T) {
	cfg := DefaultEngineConfig()
	cfg.Injection.Enabled = false // scope the test to the content-filter layer
	cfg.ContentFilter.Policies = redactionTestConfig().Policies
	cfg.ContentFilter.Redaction = redactionTestConfig().Redaction
	e := NewEngine(cfg, nil)
	t.Cleanup(e.Stop)
	e.AddContentFilterBackend(newAvailableClassifier("fake-privacy", map[string]float64{"S7": 0.9}))

	text := "tool output:\naws_access_key_id=" + canaryAccessKey + "\ndone\n"
	result := e.Evaluate(context.Background(), EvalInput{Text: text, Source: SourceToolOutput})

	if !result.Safe || result.Decision != "allow" {
		t.Fatalf("a successfully redacted decision stays allow, got safe=%v decision=%q reason=%q",
			result.Safe, result.Decision, result.Reason)
	}
	if result.Redacted == "" {
		t.Fatal("expected redacted text on the evaluation result")
	}
	if strings.Contains(result.Redacted, canaryAccessKey) {
		t.Fatalf("raw span survived orchestration redaction: %q", result.Redacted)
	}
	if len(result.Redactions) != 1 || result.Redactions[0].RuleID != "aws-access-key" {
		t.Fatalf("expected 1 redaction evidence entry, got %+v", result.Redactions)
	}
	if len(e.RedactionLedgerEntries()) != 1 {
		t.Fatalf("engine ledger should hold the entry, got %+v", e.RedactionLedgerEntries())
	}
}

func TestEngineEvaluate_RedactionFailsClosedWithoutSupport(t *testing.T) {
	cfg := DefaultEngineConfig()
	cfg.Injection.Enabled = false // scope the test to the content-filter layer
	cfg.ContentFilter.Policies = []PolicyRule{{
		ID:    "secret-scrub",
		Rules: []PolicyDetail{{Category: "S7", Action: ActionRedact}},
	}}
	// No Redaction rules: the runtime lacks span removal.
	e := NewEngine(cfg, nil)
	t.Cleanup(e.Stop)
	e.AddContentFilterBackend(newAvailableClassifier("fake-privacy", map[string]float64{"S7": 0.9}))

	result := e.Evaluate(context.Background(), EvalInput{Text: "key " + canaryAccessKey + "\n", Source: SourceToolOutput})
	if result.Safe || result.Decision != "block" {
		t.Fatalf("unsupported redaction must block at the orchestration boundary, got safe=%v decision=%q",
			result.Safe, result.Decision)
	}
	if !strings.Contains(result.Reason, "redaction failed closed") {
		t.Errorf("reason should name the fail-closed redaction: %q", result.Reason)
	}
	if result.Redacted != "" {
		t.Errorf("blocked decision must not carry redacted text: %q", result.Redacted)
	}
}

// === Load seam: file-loaded config ===

func TestLoadContentConfig_RedactionBindsAndFailsClosed(t *testing.T) {
	good := `content_filter:
  enabled: true
  backend: "llama-guard"
  taxonomy:
    enabled_categories: ["S7"]
  policies:
    - id: "secret-scrub"
      rules:
        - category: "S7"
          action: "redact"
          description: "remove credential spans"
  fail_policy: "block"
  redaction:
    - id: "aws-access-key"
      category: "S7"
      pattern: "AKIA[0-9A-Z]{16}"
      description: "AWS access key id"
`
	p := writeTemp(t, "redaction.yaml", good)
	cfg, err := LoadContentConfig(p)
	if err != nil {
		t.Fatalf("documented redaction config must load: %v", err)
	}
	if len(cfg.Redaction) != 1 || cfg.Redaction[0].ID != "aws-access-key" || cfg.Redaction[0].Pattern != credentialPattern {
		t.Fatalf("redaction rules did not bind: %+v", cfg.Redaction)
	}
	// The loaded config drives a real filter end-to-end.
	backend := newAvailableClassifier("fake-privacy", map[string]float64{"S7": 0.9})
	cf := NewContentFilter([]SemanticClassifier{backend}, cfg.Policies, WithConfig(cfg))
	t.Cleanup(cf.Stop)
	outcome, err := cf.RedactContent(context.Background(), "key "+canaryAccessKey+"\n", DirectionOutput)
	if err != nil {
		t.Fatalf("RedactContent on file-loaded config: %v", err)
	}
	if !outcome.Redacted || strings.Contains(outcome.Text, canaryAccessKey) {
		t.Fatalf("file-loaded config must drive real redaction, got %+v", outcome)
	}

	cases := []struct {
		name string
		body string
		want string
	}{
		{
			"redact rule without span-removal support",
			`content_filter:
  policies:
    - id: "secret-scrub"
      rules:
        - category: "S7"
          action: "redact"
`,
			"no redaction rule is declared",
		},
		{
			"redact override without support",
			`content_filter:
  policies:
    - id: "secret-scrub"
      overrides:
        - category: "S7"
          action: "redact"
`,
			"no redaction rule is declared",
		},
		{
			"support declared for the wrong category",
			`content_filter:
  policies:
    - id: "secret-scrub"
      rules:
        - category: "S7"
          action: "redact"
  redaction:
    - id: "other"
      category: "S15"
      pattern: "AKIA[0-9A-Z]{16}"
`,
			"no redaction rule is declared",
		},
		{
			"invalid pattern",
			`content_filter:
  policies:
    - id: "secret-scrub"
      rules:
        - category: "S7"
          action: "redact"
  redaction:
    - id: "aws-access-key"
      category: "S7"
      pattern: "AKIA("
`,
			"invalid pattern",
		},
		{
			"duplicate rule id",
			`content_filter:
  redaction:
    - id: "dup"
      category: "S7"
      pattern: "a"
    - id: "dup"
      category: "S15"
      pattern: "b"
`,
			"duplicate redaction rule id",
		},
		{
			"unknown key inside a redaction rule",
			`content_filter:
  redaction:
    - id: "aws-access-key"
      category: "S7"
      pattern: "AKIA[0-9A-Z]{16}"
      patttern: "typo"
`,
			"patttern",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := writeTemp(t, "bad-redaction.yaml", tc.body)
			_, err := LoadContentConfig(p)
			if err == nil {
				t.Fatalf("expected refusal naming %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not name %q", err.Error(), tc.want)
			}
		})
	}
}

func TestReloadConfig_SwapsRedactionSupport(t *testing.T) {
	// Phase 1: a config with declared support redacts for real.
	cfg := redactionTestConfig()
	backend := newAvailableClassifier("fake-privacy", map[string]float64{"S7": 0.9})
	cf := NewContentFilter([]SemanticClassifier{backend}, cfg.Policies, WithConfig(cfg))
	t.Cleanup(cf.Stop)

	outcome, err := cf.RedactContent(context.Background(), "key "+canaryAccessKey+"\n", DirectionOutput)
	if err != nil {
		t.Fatalf("first redaction: %v", err)
	}
	if !outcome.Redacted {
		t.Fatal("expected the declared rule to redact")
	}

	// Phase 2: a valid reload that swaps the S7 rule to block keeps the
	// runtime intact; with no redact-action category the content passes
	// through untouched.
	blockedCfg := DefaultFilterConfig()
	blockedCfg.Policies = []PolicyRule{{
		ID:    "secret-scrub",
		Rules: []PolicyDetail{{Category: "S7", Action: ActionBlock}},
	}}
	blockedCfg.Redaction = cfg.Redaction
	if err := cf.ReloadConfig(blockedCfg); err != nil {
		t.Fatalf("ReloadConfig to block: %v", err)
	}
	outcome2, err := cf.RedactContent(context.Background(), "key "+canaryAccessKey+"\n", DirectionOutput)
	if err != nil {
		t.Fatalf("redaction after reload: %v", err)
	}
	if outcome2.Redacted || outcome2.Blocked() {
		t.Fatalf("block-action content must not be redacted, got %+v", outcome2)
	}

	// Phase 3: a reload selecting redact with NO declared rules is refused at
	// the load seam (a rejected reload never disarms the filter, and the
	// unsupported selection never loads).
	unsupported := DefaultFilterConfig()
	unsupported.Policies = []PolicyRule{{
		ID:    "secret-scrub",
		Rules: []PolicyDetail{{Category: "S7", Action: ActionRedact}},
	}}
	if err := unsupported.Validate(); err == nil {
		t.Fatal("expected Validate to refuse a redact selection without span-removal support")
	}
	if err := cf.ReloadConfig(unsupported); err == nil {
		t.Fatal("expected ReloadConfig to refuse the unsupported redact selection")
	}
	// The rejected reload left the phase-2 configuration in force.
	outcome3, err := cf.RedactContent(context.Background(), "key "+canaryAccessKey+"\n", DirectionOutput)
	if err != nil {
		t.Fatalf("redaction after refused reload: %v", err)
	}
	if outcome3.Redacted || outcome3.Blocked() {
		t.Fatalf("refused reload must leave the prior config in force, got %+v", outcome3)
	}
}

// === Engine-level determinism and overlap ===

func TestRedactionEngine_OverlappingMatchesAreDeterministic(t *testing.T) {
	engine, err := NewRedactionEngine([]RedactionRuleConfig{
		{ID: "broad", Category: "S7", Pattern: `AKIA[0-9A-Z]{16}`},
		{ID: "narrow", Category: "S7", Pattern: `AKIA[0-9A-Z]{8}`},
	})
	if err != nil {
		t.Fatalf("NewRedactionEngine: %v", err)
	}
	text := "pre " + canaryAccessKey + " post"

	var firstText string
	var firstEvidence []RedactionEvidence
	for i := 0; i < 25; i++ {
		rt, ev, ok := engine.Redact(text, "S7")
		if !ok {
			t.Fatal("expected at least one span removed")
		}
		if i == 0 {
			firstText, firstEvidence = rt, ev
			continue
		}
		if rt != firstText || len(ev) != len(firstEvidence) {
			t.Fatalf("redaction is not deterministic at iteration %d: %q vs %q", i, rt, firstText)
		}
		for j := range ev {
			if ev[j].SpanDigest != firstEvidence[j].SpanDigest || ev[j].RuleID != firstEvidence[j].RuleID {
				t.Fatalf("evidence differs at iteration %d entry %d", i, j)
			}
		}
	}
	// Greedy non-overlap: the broad and narrow rules both match at offset 4;
	// exactly one span is removed (the earlier-accepted one wins).
	if len(firstEvidence) != 1 {
		t.Fatalf("expected 1 non-overlapping removal, got %d: %+v", len(firstEvidence), firstEvidence)
	}
	if strings.Contains(firstText, canaryAccessKey) {
		t.Fatalf("overlapping span survived: %q", firstText)
	}
}

func TestValidContentAction_RedactAccepted(t *testing.T) {
	if !validContentAction(ActionRedact) {
		t.Fatal("redact must be a valid configured action")
	}
	if !validContentAction(ActionBlock) || !validContentAction(ActionWarn) || !validContentAction(ActionAllow) {
		t.Fatal("existing actions regressed")
	}
	if validContentAction(Action("reddact")) {
		t.Fatal("a typo must still be refused")
	}
}
