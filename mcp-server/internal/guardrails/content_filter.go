// spec: CATEGORIES-AND-ACTIONS-02, CATEGORIES-AND-ACTIONS-03, EVIDENCE-AND-CONFORMANCE-04, SEMANTIC-FILTERING-CATEGORIES-AND-ACTIONS-02, SEMANTIC-FILTERING-CATEGORIES-AND-ACTIONS-03, SEMANTIC-FILTERING-EVIDENCE-AND-CONFORMANCE-01
// Package guardrails provides semantic content filtering for the MCP server.
//
// This module implements Spec 02: Semantic Content Filtering — a multi-classifier
// system that evaluates text against configurable safety policies before it
// reaches the agent or leaves the agent's outputs.
//
// The taxonomy extends Llama Guard S1-S13 with two coding-specific categories:
// S14 (Code Abuse) and S15 (Data Exfiltration).
package guardrails

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// ContentDirection indicates whether the text is entering or leaving the agent.
type ContentDirection string

const (
	DirectionInput  ContentDirection = "input"
	DirectionOutput ContentDirection = "output"
)

// CategoryResult is the classification result for a single safety category.
type CategoryResult struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Action Action  `json:"action"`
	Reason string  `json:"reason,omitempty"`
}

// ClassificationResult is the complete output of content classification.
type ClassificationResult struct {
	Safe        bool             `json:"safe"`
	OverallRisk float64          `json:"overall_risk"`
	Categories  []CategoryResult `json:"categories"`
	Backend     string           `json:"backend"`
	LatencyMs   int64            `json:"latency_ms"`
	Direction   ContentDirection `json:"direction,omitempty"`
}

// IsBlocked returns true if any category triggered a block action.
func (r *ClassificationResult) IsBlocked() bool {
	for _, c := range r.Categories {
		if c.Action == ActionBlock {
			return true
		}
	}
	return false
}

// ContentViolation represents a policy violation detected during classification.
type ContentViolation struct {
	CategoryID   string  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Score        float64 `json:"score"`
	Action       Action  `json:"action"`
	Reason       string  `json:"reason"`
}

// PolicyResult is the output of checking text against a specific policy.
type PolicyResult struct {
	PolicyID   string             `json:"policy_id"`
	Compliant  bool               `json:"compliant"`
	Violations []ContentViolation `json:"violations"`
}

// SemanticClassifier defines the interface for semantic content classification backends.
type SemanticClassifier interface {
	Name() string
	Classify(ctx context.Context, text string) (map[string]float64, error)
	Available(ctx context.Context) bool
}

// ContentFilter orchestrates classification and policy enforcement.
type ContentFilter struct {
	backends     []SemanticClassifier
	policyEngine *PolicyEngine
	cache        *ResultCache
	config       *ContentFilterConfig
	// redaction is the configured span-removal runtime (nil when the config
	// declares no redaction rules). A redact-action category mediated
	// against a nil engine fails closed — the runtime lacks span removal.
	redaction *RedactionEngine
	mu        sync.RWMutex
}

// NewContentFilter creates a content filter with the specified backends and policies.
func NewContentFilter(backends []SemanticClassifier, policies []PolicyRule, opts ...FilterOption) *ContentFilter {
	cfg := DefaultFilterConfig()
	cf := &ContentFilter{
		backends:     backends,
		policyEngine: NewPolicyEngineWithConfig(policies, cfg.Thresholds, cfg.Taxonomy.EnabledCategories, cfg.Taxonomy.CustomCategories),
		cache:        NewResultCache(60 * time.Second),
		config:       cfg,
	}
	for _, opt := range opts {
		opt(cf)
	}
	// Rebuild policy engine if config was overridden. The taxonomy and
	// thresholds both come from the config, so a filter built with an
	// explicit config evaluates exactly the categories that config declares.
	if cf.config != nil {
		cf.policyEngine = NewPolicyEngineWithConfig(policies, cf.config.Thresholds,
			cf.config.Taxonomy.EnabledCategories, cf.config.Taxonomy.CustomCategories)
		cf.redaction = buildRedactionEngine(cf.config)
	}
	return cf
}

// buildRedactionEngine compiles the config's declared redaction rules. A
// file-loaded config was already validated by LoadContentConfig/ReloadConfig;
// a programmatic construction can bypass that, so a broken declaration leaves
// the engine nil (logged) and every redact selection fails closed at decision
// time instead of panicking at construction.
func buildRedactionEngine(cfg *ContentFilterConfig) *RedactionEngine {
	if cfg == nil || len(cfg.Redaction) == 0 {
		return nil
	}
	engine, err := NewRedactionEngine(cfg.Redaction)
	if err != nil {
		slog.Error("redaction rules failed to compile; redaction will fail closed", "error", err)
		return nil
	}
	return engine
}

// FilterOption configures the content filter.
type FilterOption func(*ContentFilter)

// WithCacheTTL overrides the default cache TTL (60s).
func WithCacheTTL(ttl time.Duration) FilterOption {
	return func(cf *ContentFilter) {
		cf.cache = NewResultCache(ttl)
	}
}

// WithCacheMaxSize overrides the default cache entry cap (DefaultCacheMaxSize).
func WithCacheMaxSize(maxSize int) FilterOption {
	return func(cf *ContentFilter) {
		cf.cache = newResultCache(cf.cache.ttl, maxSize)
	}
}

// WithConfig sets the content filter configuration.
func WithConfig(cfg *ContentFilterConfig) FilterOption {
	return func(cf *ContentFilter) {
		cf.config = cfg
	}
}

// Classify performs end-to-end content classification.
func (cf *ContentFilter) Classify(ctx context.Context, text string, direction ContentDirection) (*ClassificationResult, error) {
	if text == "" {
		return &ClassificationResult{
			Safe:      true,
			Backend:   "none",
			LatencyMs: 0,
			Direction: direction,
		}, nil
	}

	cacheKey := cf.cacheKey(text, direction)
	if cached := cf.cache.Get(cacheKey); cached != nil {
		return cached, nil
	}

	startTime := time.Now()
	var lastErr error
	var categoryScores map[string]float64
	var backendUsed string

	// Take a snapshot of backends under read lock to avoid data race
	// with concurrent AddContentFilterBackend calls.
	cf.mu.RLock()
	backends := make([]SemanticClassifier, len(cf.backends))
	copy(backends, cf.backends)
	cf.mu.RUnlock()

	for _, backend := range backends {
		if !backend.Available(ctx) {
			slog.Debug("Backend unavailable, skipping",
				"backend", backend.Name(),
			)
			continue
		}

		scores, err := backend.Classify(ctx, text)
		if err != nil {
			slog.Warn("Backend classification failed",
				"backend", backend.Name(),
				"error", err,
			)
			lastErr = err
			continue
		}
		categoryScores = scores
		backendUsed = backend.Name()
		break
	}

	if categoryScores == nil {
		if cf.config.FailPolicy == ContentFailPolicyBlock {
			// Fail-closed: block content when backends unavailable.
			// Return the block result without an error — the result IS the decision.
			errMsg := "all backends unavailable"
			if lastErr != nil {
				errMsg = fmt.Sprintf("all backends failed: %v", lastErr)
			}
			return &ClassificationResult{
				Safe:        false,
				OverallRisk: 1.0,
				Categories: []CategoryResult{{
					ID:     "SYSTEM",
					Name:   "System Error",
					Score:  1.0,
					Action: ActionBlock,
					Reason: errMsg,
				}},
				Backend:   "fail-closed",
				LatencyMs: time.Since(startTime).Milliseconds(),
				Direction: direction,
			}, nil
		}
		slog.Warn("All classification backends failed, failing open",
			"text_len", len(text),
		)
		return &ClassificationResult{
			Safe:      true,
			Backend:   "fail-open",
			LatencyMs: time.Since(startTime).Milliseconds(),
			Direction: direction,
		}, nil
	}

	result := cf.policyEngine.Evaluate(categoryScores, backendUsed)
	result.LatencyMs = time.Since(startTime).Milliseconds()
	result.Direction = direction

	cf.cache.Set(cacheKey, result)

	// Return a copy so the caller cannot mutate the cached entry.
	return copyResult(result), nil
}

// Stop releases the background cache prune goroutine.
func (cf *ContentFilter) Stop() {
	cf.mu.Lock()
	defer cf.mu.Unlock()
	if cf.cache != nil {
		cf.cache.Stop()
	}
}

// BackendCount reports how many semantic backends are configured.
//
// Callers need this to distinguish "the classifier examined the text and found
// a problem" from "there was no classifier". Classify() fails closed in both
// cases (Spec 02, P5/D-18), which is correct for a filter asked a direct
// question, but a caller composing a safety chain must be able to say that the
// content layer did not run rather than report every output as harmful.
func (cf *ContentFilter) BackendCount() int {
	cf.mu.RLock()
	defer cf.mu.RUnlock()
	return len(cf.backends)
}

// AddContentFilterBackend appends a semantic classification backend. Adding a
// backend changes which classification results are produced, so the cache is
// invalidated to avoid serving stale results.
func (cf *ContentFilter) AddContentFilterBackend(backend SemanticClassifier) {
	cf.mu.Lock()
	defer cf.mu.Unlock()
	cf.backends = append(cf.backends, backend)
	if cf.cache != nil {
		cf.cache.Clear()
	}
}

// UpdateRules replaces the policy rules used for classification. Because rule
// changes can flip category actions, the cache is invalidated so stale results
// are not served until the TTL expires.
func (cf *ContentFilter) UpdateRules(rules []PolicyRule) {
	cf.mu.Lock()
	defer cf.mu.Unlock()
	cf.policyEngine = NewPolicyEngineWithConfig(rules, cf.config.Thresholds,
		cf.config.Taxonomy.EnabledCategories, cf.config.Taxonomy.CustomCategories)
	if cf.cache != nil {
		cf.cache.Clear()
	}
}

// ReloadConfig validates and atomically swaps the active ContentFilterConfig
// (Spec 02 Sec. 3.2 hot-reload). A rejected config leaves the existing policy
// engine and cache untouched so a bad reload never disarms the filter.
func (cf *ContentFilter) ReloadConfig(cfg *ContentFilterConfig) error {
	if cfg == nil {
		return fmt.Errorf("content filter config is nil")
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	cf.mu.Lock()
	defer cf.mu.Unlock()
	cf.config = cfg
	cf.policyEngine = NewPolicyEngineWithConfig(cfg.Policies, cfg.Thresholds,
		cfg.Taxonomy.EnabledCategories, cfg.Taxonomy.CustomCategories)
	cf.redaction = buildRedactionEngine(cfg)
	if cf.cache != nil {
		cf.cache.Clear()
	}
	return nil
}

// ClassifyStream incrementally classifies streamed chunks (Spec 02 streaming
// mode). Each chunk is appended to the running buffer and evaluated; if any
// prefix triggers a block decision (`IsBlocked()`), classification halts
// immediately and returns the blocking result without waiting for the rest of
// the stream.
func (cf *ContentFilter) ClassifyStream(ctx context.Context, chunks <-chan string, direction ContentDirection) (*ClassificationResult, error) {
	var buf strings.Builder
	var last *ClassificationResult
	sawChunk := false
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case chunk, ok := <-chunks:
			if !ok {
				if !sawChunk {
					return cf.Classify(ctx, "", direction)
				}
				return last, nil
			}
			sawChunk = true
			buf.WriteString(chunk)
			res, err := cf.Classify(ctx, buf.String(), direction)
			if err != nil {
				return nil, err
			}
			last = res
			if res.IsBlocked() {
				return res, nil
			}
		}
	}
}

// CheckPolicy checks if text complies with a specific named policy.
func (cf *ContentFilter) CheckPolicy(ctx context.Context, text string, policyID string) (*PolicyResult, error) {
	result, err := cf.Classify(ctx, text, DirectionOutput)
	if err != nil {
		return nil, err
	}

	return cf.policyEngine.CheckPolicy(result, policyID), nil
}

// RedactContent is the redaction decision path (Spec 02, RUN-05): it
// classifies the text and, for every category whose policy action is redact,
// removes the declared offending spans BEFORE returning content, recording
// the removed-span digest, category, and rule in the evidence ledger.
//
// Fail-closed semantics (both seams required by the evidence delta):
//
//   - A redact category with no span-removal rule declared (engine nil or no
//     rule for the category) means the runtime cannot remove spans: the
//     decision fails closed and redaction is NOT reported as exercised.
//   - A redact category whose declared rules match no span means nothing was
//     removed: same fail-closed treatment. A redaction that removes nothing
//     is not a redaction.
//   - Any failure fails the whole decision closed: the original text is
//     returned (no partial redaction claim), nothing is recorded in the
//     ledger, and the caller blocks.
func (cf *ContentFilter) RedactContent(ctx context.Context, text string, direction ContentDirection) (*RedactionOutcome, error) {
	result, err := cf.Classify(ctx, text, direction)
	if err != nil {
		return nil, err
	}

	cats := redactCategories(result)
	if len(cats) == 0 {
		return &RedactionOutcome{Text: text, Classification: result}, nil
	}

	cf.mu.RLock()
	engine := cf.redaction
	cf.mu.RUnlock()

	outcome := &RedactionOutcome{Classification: result}
	redactedText := text
	var evidence []RedactionEvidence
	var failures []RedactionFailure

	for _, cat := range cats {
		if !engine.SupportsCategory(cat) {
			failures = append(failures, RedactionFailure{
				Category: cat,
				Reason:   fmt.Sprintf("category %s selected redact but the configured runtime declares no span-removal rule for it", cat),
			})
			continue
		}
		rt, ev, ok := engine.Redact(redactedText, cat)
		if !ok {
			failures = append(failures, RedactionFailure{
				Category: cat,
				Reason:   fmt.Sprintf("category %s selected redact but no declared span matched the content", cat),
			})
			continue
		}
		redactedText = rt
		evidence = append(evidence, ev...)
	}

	if len(failures) > 0 {
		// Fail closed: redaction was not exercised; the content is blocked
		// rather than returned half-redacted.
		outcome.Text = text
		outcome.FailedClosed = failures
		return outcome, nil
	}

	outcome.Text = redactedText
	outcome.Redacted = true
	outcome.Redactions = evidence
	engine.Ledger().Record(evidence...)
	return outcome, nil
}

// RedactionLedgerEntries returns a copy of the evidence ledger: every
// exercised redaction's digest, category, and rule — never raw removed
// content.
func (cf *ContentFilter) RedactionLedgerEntries() []RedactionEvidence {
	cf.mu.RLock()
	engine := cf.redaction
	cf.mu.RUnlock()
	if engine == nil {
		return nil
	}
	return engine.Ledger().Entries()
}

func (cf *ContentFilter) cacheKey(text string, direction ContentDirection) string {
	h := sha256.New()
	h.Write([]byte(text))
	h.Write([]byte(direction))
	return hex.EncodeToString(h.Sum(nil))
}
