package guardrails

// Semantic redaction (Spec 02 — change
// `implement-semantic-redaction-evidence`, RUN-05).
//
// The canonical specs declare redaction as a mediation action:
//
//   - semantic-filtering-categories-and-actions: a bundle selecting redact
//     SHALL be accepted only when the configured runtime supports span
//     removal and the required redaction evidence; otherwise the policy load
//     or the decision SHALL fail closed.
//   - semantic-filtering-evidence-and-conformance: when the policy action is
//     redact the runtime SHALL remove the offending span before returning
//     content, record a cryptographic digest of the removed span, the
//     category, and the triggered rule in the evidence envelope, and never
//     store raw sensitive content in the ledger.
//
// This file implements that contract at the Go runtime boundary:
//
//   - RedactionRuleConfig declares a span-removal rule: a category, a regular
//     expression identifying the offending span, and an optional replacement.
//   - RedactionEngine compiles the declared rules and removes the spans of a
//     triggered category deterministically (rules ordered by id, matches
//     ordered by offset, right-to-left replacement so earlier offsets stay
//     valid).
//   - RedactionLedger accumulates evidence entries — removed-span digest,
//     category, rule identity, offset, length, replacement — and never the
//     raw span.
//   - ContentFilter.RedactContent mediates: classify, remove the declared
//     spans of every redact-action category, record the evidence, and fail
//     closed when a selected redact category has no span-removal support or
//     the declared rules match no span (a redaction that removes nothing is
//     not a redaction).

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// defaultRedactionMarker is the deterministic replacement template applied
// when a redaction rule declares no explicit replacement. The marker
// DISCLOSES that a span was removed (and names the rule) without carrying the
// removed content: the agent receives the span removed and disclosed.
const defaultRedactionMarker = "[REDACTED:%s]"

// RedactionRuleConfig is a declared span-removal rule for a redact-action
// category. It is configuration: the runtime (RedactionEngine) compiles it.
type RedactionRuleConfig struct {
	// ID is the rule identity recorded in the evidence ledger.
	ID string `yaml:"id" json:"id"`
	// Category is the safety category the rule removes spans for.
	Category string `yaml:"category" json:"category"`
	// Pattern is the regular expression identifying one offending span.
	Pattern string `yaml:"pattern" json:"pattern"`
	// Replacement overrides the default "[REDACTED:<id>]" marker.
	Replacement string `yaml:"replacement,omitempty" json:"replacement,omitempty"`
	// Description is free-form operator documentation.
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// replacementOrDefault resolves the effective replacement text.
func (r RedactionRuleConfig) replacementOrDefault() string {
	if strings.TrimSpace(r.Replacement) != "" {
		return r.Replacement
	}
	return fmt.Sprintf(defaultRedactionMarker, r.ID)
}

// compiledRedactionRule is a RedactionRuleConfig with its pattern compiled.
type compiledRedactionRule struct {
	id          string
	category    string
	pattern     *regexp.Regexp
	replacement string
	description string
}

// RedactionEvidence is the ledger entry for ONE removed span. It carries the
// removed span's cryptographic digest, its category, and the triggered rule —
// never the raw span itself. That absence IS the contract: the ledger is
// readable by auditors without becoming a secret store.
type RedactionEvidence struct {
	Category    string    `json:"category"`
	RuleID      string    `json:"rule_id"`
	SpanDigest  string    `json:"span_digest"`
	SpanOffset  int       `json:"span_offset"`
	SpanLength  int       `json:"span_length"`
	Replacement string    `json:"replacement"`
	RedactedAt  time.Time `json:"redacted_at"`
}

// RedactionFailure records a redact-action category the runtime could not
// execute: no span-removal rule was declared for it, or the declared rules
// matched no span in the content. Either way redaction was NOT exercised and
// the decision fails closed rather than reporting a removal that did not
// happen.
type RedactionFailure struct {
	Category string `json:"category"`
	Reason   string `json:"reason"`
}

// RedactionOutcome is the result of mediating content through redaction.
// Text is the content to return: the redacted text when redaction was
// exercised, the original text when no redact action applied or the decision
// failed closed (the caller blocks rather than shipping a partial redaction).
type RedactionOutcome struct {
	Text           string                `json:"text"`
	Classification *ClassificationResult `json:"classification,omitempty"`
	Redacted       bool                  `json:"redacted"`
	Redactions     []RedactionEvidence   `json:"redactions,omitempty"`
	FailedClosed   []RedactionFailure    `json:"failed_closed,omitempty"`
}

// Blocked reports whether mediation failed closed: a selected redact action
// the configured runtime cannot execute (or cannot demonstrate).
func (o *RedactionOutcome) Blocked() bool {
	return o != nil && len(o.FailedClosed) > 0
}

// RedactionLedger is the append-only evidence ledger for exercised
// redactions. It records digests and metadata only; raw removed content
// never enters it.
type RedactionLedger struct {
	mu      sync.Mutex
	entries []RedactionEvidence
}

func newRedactionLedger() *RedactionLedger { return &RedactionLedger{} }

// Record appends evidence entries.
func (l *RedactionLedger) Record(entries ...RedactionEvidence) {
	if l == nil || len(entries) == 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, entries...)
}

// Entries returns a copy of the ledger in recording order.
func (l *RedactionLedger) Entries() []RedactionEvidence {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]RedactionEvidence, len(l.entries))
	copy(out, l.entries)
	return out
}

// RedactionEngine is the configured span-removal runtime: the compiled
// redaction rules plus the evidence ledger they write to. A ContentFilter
// built from a config that declares no redaction rules has NO engine — that
// absence is exactly the "runtime lacks span removal" condition the
// fail-closed path detects.
type RedactionEngine struct {
	rules      []compiledRedactionRule // ordered by id for determinism
	byCategory map[string][]int        // category -> indices into rules
	ledger     *RedactionLedger
}

// NewRedactionEngine compiles the declared redaction rules. It fails on a
// rule with no id, no category, no pattern, a duplicate id, or an
// uncompilable pattern.
func NewRedactionEngine(rules []RedactionRuleConfig) (*RedactionEngine, error) {
	if err := validateRedactionRules(rules); err != nil {
		return nil, err
	}
	compiled := make([]compiledRedactionRule, 0, len(rules))
	for _, r := range rules {
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("redaction rule %q has invalid pattern %q: %w", r.ID, r.Pattern, err)
		}
		compiled = append(compiled, compiledRedactionRule{
			id:          r.ID,
			category:    r.Category,
			pattern:     re,
			replacement: r.replacementOrDefault(),
			description: r.Description,
		})
	}
	sort.Slice(compiled, func(i, j int) bool { return compiled[i].id < compiled[j].id })
	byCat := make(map[string][]int, len(rules))
	for i, r := range compiled {
		byCat[r.category] = append(byCat[r.category], i)
	}
	return &RedactionEngine{rules: compiled, byCategory: byCat, ledger: newRedactionLedger()}, nil
}

// Ledger exposes the engine's evidence ledger.
func (e *RedactionEngine) Ledger() *RedactionLedger {
	if e == nil {
		return nil
	}
	return e.ledger
}

// RuleCount reports how many rules the engine compiled.
func (e *RedactionEngine) RuleCount() int {
	if e == nil {
		return 0
	}
	return len(e.rules)
}

// SupportsCategory reports whether the runtime declares at least one
// span-removal rule for the category — i.e. whether the runtime CAN remove
// that category's offending spans.
func (e *RedactionEngine) SupportsCategory(category string) bool {
	if e == nil {
		return false
	}
	return len(e.byCategory[category]) > 0
}

// RuleIDsFor returns the declared rule ids for a category, sorted.
func (e *RedactionEngine) RuleIDsFor(category string) []string {
	if e == nil {
		return nil
	}
	idxs := e.byCategory[category]
	out := make([]string, 0, len(idxs))
	for _, i := range idxs {
		out = append(out, e.rules[i].id)
	}
	sort.Strings(out)
	return out
}

// Redact removes every span declared by the category's rules from text.
// It returns the redacted text, one evidence entry per removed span
// (ordered by offset), and whether at least one span was removed.
//
// Determinism: matches from all of the category's rules are collected,
// ordered by offset (ties by rule id), greedily accepted without overlap,
// and replaced right-to-left so earlier offsets stay valid.
func (e *RedactionEngine) Redact(text, category string) (string, []RedactionEvidence, bool) {
	if e == nil {
		return text, nil, false
	}
	idxs := e.byCategory[category]
	if len(idxs) == 0 {
		return text, nil, false
	}

	type spanMatch struct {
		start, end int
		rule       int
	}
	var matches []spanMatch
	for _, i := range idxs {
		for _, loc := range e.rules[i].pattern.FindAllStringIndex(text, -1) {
			matches = append(matches, spanMatch{start: loc[0], end: loc[1], rule: i})
		}
	}
	if len(matches) == 0 {
		return text, nil, false
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].start != matches[j].start {
			return matches[i].start < matches[j].start
		}
		return e.rules[matches[i].rule].id < e.rules[matches[j].rule].id
	})

	// Greedy non-overlapping acceptance, then right-to-left replacement.
	accepted := make([]spanMatch, 0, len(matches))
	lastEnd := -1
	for _, m := range matches {
		if m.start < lastEnd {
			continue // overlaps an already-accepted span
		}
		accepted = append(accepted, m)
		lastEnd = m.end
	}

	out := []byte(text)
	evidence := make([]RedactionEvidence, 0, len(accepted))
	now := time.Now().UTC()
	for i := len(accepted) - 1; i >= 0; i-- {
		m := accepted[i]
		r := &e.rules[m.rule]
		span := text[m.start:m.end]
		out = append(out[:m.start], append([]byte(r.replacement), out[m.end:]...)...)
		sum := sha256.Sum256([]byte(span))
		evidence = append(evidence, RedactionEvidence{
			Category:    r.category,
			RuleID:      r.id,
			SpanDigest:  "sha256:" + hex.EncodeToString(sum[:]),
			SpanOffset:  m.start,
			SpanLength:  m.end - m.start,
			Replacement: r.replacement,
			RedactedAt:  now,
		})
	}
	// Evidence is ordered by offset regardless of replacement direction.
	sort.SliceStable(evidence, func(i, j int) bool { return evidence[i].SpanOffset < evidence[j].SpanOffset })
	return string(out), evidence, true
}

// validateRedactionRules checks the declared rule set for shape and
// compilability. It is called by both NewRedactionEngine and
// ContentFilterConfig.Validate so the load seam and the runtime agree.
func validateRedactionRules(rules []RedactionRuleConfig) error {
	seen := make(map[string]bool, len(rules))
	for i, r := range rules {
		if strings.TrimSpace(r.ID) == "" {
			return fmt.Errorf("redaction rule %d declares no id", i)
		}
		if seen[r.ID] {
			return fmt.Errorf("duplicate redaction rule id %q", r.ID)
		}
		seen[r.ID] = true
		if strings.TrimSpace(r.Category) == "" {
			return fmt.Errorf("redaction rule %q declares no category", r.ID)
		}
		if r.Pattern == "" {
			return fmt.Errorf("redaction rule %q declares no pattern", r.ID)
		}
		if _, err := regexp.Compile(r.Pattern); err != nil {
			return fmt.Errorf("redaction rule %q has invalid pattern %q: %w", r.ID, r.Pattern, err)
		}
	}
	return nil
}

// redactionSupportForCategory reports whether the declared rule set contains
// at least one span-removal rule for the category.
func redactionSupportForCategory(rules []RedactionRuleConfig, category string) bool {
	for _, r := range rules {
		if r.Category == category && strings.TrimSpace(r.Pattern) != "" {
			return true
		}
	}
	return false
}

// validateRedactionSelections enforces the load-seam fail-closed rule: a
// bundle that selects redact for a category SHALL be accepted only when the
// configured runtime supports span removal — i.e. a redaction rule is
// declared for that category. A selection without support is refused at
// load/policy-load instead of silently degrading at decision time.
func validateRedactionSelections(redaction []RedactionRuleConfig, policies []PolicyRule) error {
	for _, p := range policies {
		for _, d := range p.Rules {
			if d.Action == ActionRedact && !redactionSupportForCategory(redaction, d.Category) {
				return fmt.Errorf("content filter policy %q selects redact for %s but no redaction rule is declared: the runtime cannot remove spans (fail closed)", p.ID, d.Category)
			}
		}
		for _, o := range p.Overrides {
			if o.Action == ActionRedact && !redactionSupportForCategory(redaction, o.Category) {
				return fmt.Errorf("content filter policy %q override selects redact for %s but no redaction rule is declared: the runtime cannot remove spans (fail closed)", p.ID, o.Category)
			}
		}
	}
	return nil
}

// hasRedactAction reports whether any category of a classification result
// carries the redact action.
func hasRedactAction(r *ClassificationResult) bool {
	if r == nil {
		return false
	}
	for _, c := range r.Categories {
		if c.Action == ActionRedact {
			return true
		}
	}
	return false
}

// redactCategories returns the ids of every redact-action category in the
// result, sorted for deterministic mediation order (classification results
// are built from map iteration and are otherwise unordered).
func redactCategories(r *ClassificationResult) []string {
	if r == nil {
		return nil
	}
	seen := make(map[string]bool)
	var cats []string
	for _, c := range r.Categories {
		if c.Action == ActionRedact && !seen[c.ID] {
			seen[c.ID] = true
			cats = append(cats, c.ID)
		}
	}
	sort.Strings(cats)
	return cats
}
