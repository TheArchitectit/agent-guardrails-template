// spec: PROMPT-INJECTION-EVIDENCE-AND-CONFORMANCE-04
package guardrails

// Conformance report production (RUN-06): the required release status check
// runs the REAL harnesses over the declared corpora, binds the measured
// outputs to the full report identity, and retains the envelope immutably.
//
// The producer is deliberately separate from the gate: generation produces
// and retains; the gate retrieves, verifies, and decides. A report is never
// "produced in memory and judged" — what the gate sees is the retained
// artifact, which is the same thing an auditor would retrieve later.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ConformanceReportInputs are the declared inputs of a report production run.
// Every identity field is required; the corpora and policies are the actual
// evaluation inputs whose digests bind the identity.
type ConformanceReportInputs struct {
	Candidate         string
	SourceRevision    string
	ClassifierID      string
	ClassifierVersion string
	// ClassifierConfigDigest binds the classifier configuration (pipeline
	// config, classifier identity). Computed by the caller from the real
	// configuration — ConformanceDigestJSON is the canonical encoder.
	ClassifierConfigDigest string
	// PolicyDigest binds the conformance policies and the content-filter
	// policy set evaluated under.
	PolicyDigest   string
	RuntimeProfile string

	InjectionCorpus []InjectionFixture
	SemanticCorpus  []SemanticFixture
	InjectionPolicy InjectionConformancePolicy
	SemanticPolicy  SemanticConformancePolicy

	// GeneratedAt overrides the envelope timestamp (tests and replay runs);
	// zero means now.
	GeneratedAt time.Time
}

// ConformanceCorpusVersion computes the content-addressed corpus version: the
// digest over both corpora. Content addressing (rather than a declared name)
// means the bound version cannot drift from the corpus it describes.
func ConformanceCorpusVersion(injection []InjectionFixture, semantic []SemanticFixture) (string, error) {
	type corpusBody struct {
		Injection []InjectionFixture `json:"injection"`
		Semantic  []SemanticFixture  `json:"semantic"`
	}
	return DigestConformanceJSON(corpusBody{Injection: injection, Semantic: semantic})
}

// ProduceReleaseConformanceReport runs both conformance harnesses over the
// declared corpora, binds the results to the report identity, and retains the
// envelope in the store. When a report is ALREADY retained for the identity,
// retention refuses the overwrite (immutability) and the previously retained
// envelope is returned with preExisting=true: same identity, same report —
// never two reports claiming one identity.
func ProduceReleaseConformanceReport(
	ctx context.Context,
	pipeline *Pipeline,
	filter *ContentFilter,
	inputs ConformanceReportInputs,
	store *ReportStore,
) (env *ConformanceReportEnvelope, preExisting bool, err error) {
	if err := inputs.validate(); err != nil {
		return nil, false, err
	}
	if pipeline == nil {
		return nil, false, fmt.Errorf("conformance report production: injection pipeline is required")
	}
	if filter == nil {
		return nil, false, fmt.Errorf("conformance report production: content filter is required")
	}
	if store == nil {
		return nil, false, fmt.Errorf("conformance report production: report store is required")
	}

	// The identity must describe the classifier that ACTUALLY runs: a declared
	// version that disagrees with the active backend is a report bound to a
	// claim nobody measured.
	active := filter.ActiveClassifierVersion(ctx)
	if active == "" {
		return nil, false, fmt.Errorf("conformance report production: content filter has no available classifier backend")
	}
	if active != inputs.ClassifierVersion {
		return nil, false, fmt.Errorf("conformance report production declares classifier version %q but the active backend is %q", inputs.ClassifierVersion, active)
	}

	// The real harnesses, not metric-function echoes.
	injReport, err := RunInjectionConformance(ctx, pipeline, inputs.InjectionCorpus, inputs.InjectionPolicy)
	if err != nil {
		return nil, false, fmt.Errorf("injection conformance: %w", err)
	}
	semReport, err := RunSemanticConformance(ctx, filter, inputs.SemanticCorpus, inputs.SemanticPolicy)
	if err != nil {
		return nil, false, fmt.Errorf("semantic conformance: %w", err)
	}

	corpusVersion, err := ConformanceCorpusVersion(inputs.InjectionCorpus, inputs.SemanticCorpus)
	if err != nil {
		return nil, false, err
	}

	generatedAt := inputs.GeneratedAt
	if generatedAt.IsZero() {
		generatedAt = time.Now().UTC()
	}

	env = &ConformanceReportEnvelope{
		Identity: ReportIdentity{
			Candidate:              inputs.Candidate,
			SourceRevision:         inputs.SourceRevision,
			CorpusVersion:          corpusVersion,
			ClassifierID:           inputs.ClassifierID,
			ClassifierVersion:      inputs.ClassifierVersion,
			ClassifierConfigDigest: inputs.ClassifierConfigDigest,
			PolicyDigest:           inputs.PolicyDigest,
			RuntimeProfile:         inputs.RuntimeProfile,
		},
		GeneratedAt: generatedAt.UTC(),
		Payload: ConformancePayload{
			Injection: injReport,
			Semantic:  semReport,
		},
	}
	if err := env.computeDigests(); err != nil {
		return nil, false, err
	}

	if err := store.Retain(env); err != nil {
		if !errors.Is(err, ErrConformanceReportExists) {
			return nil, false, err
		}
		// Immutable retention: a report already exists for this identity. Do
		// not overwrite — retrieve and return the retained envelope.
		existing, lerr := store.Load(env.Identity)
		if lerr != nil {
			return nil, false, fmt.Errorf("report already retained for identity %s but could not be retrieved: %w", env.IdentityDigest, lerr)
		}
		return existing, true, nil
	}
	return env, false, nil
}

// validate checks every declared input before anything runs: a production run
// missing a binding field would retain an envelope the gate could only reject.
func (i ConformanceReportInputs) validate() error {
	id := ReportIdentity{
		Candidate:              i.Candidate,
		SourceRevision:         i.SourceRevision,
		ClassifierID:           i.ClassifierID,
		ClassifierVersion:      i.ClassifierVersion,
		ClassifierConfigDigest: i.ClassifierConfigDigest,
		PolicyDigest:           i.PolicyDigest,
		RuntimeProfile:         i.RuntimeProfile,
	}
	// CorpusVersion is computed, so only the caller-declared fields are
	// checked here.
	for _, f := range id.fields() {
		if f.name == "corpus_version" {
			continue
		}
		if strings.TrimSpace(f.value) == "" {
			return fmt.Errorf("conformance report inputs are missing %s", f.name)
		}
	}
	if len(i.InjectionCorpus) == 0 {
		return fmt.Errorf("conformance report inputs declare an empty injection corpus")
	}
	if len(i.SemanticCorpus) == 0 {
		return fmt.Errorf("conformance report inputs declare an empty semantic corpus")
	}
	if len(i.InjectionPolicy.CategoryThresholds) == 0 {
		return fmt.Errorf("conformance report inputs declare no injection category thresholds")
	}
	if i.SemanticPolicy.MaxFalsePositiveRate <= 0 || i.SemanticPolicy.MaxFalseNegativeRate <= 0 {
		return fmt.Errorf("conformance report inputs declare non-positive semantic FP/FN budgets")
	}
	return nil
}

// ConformancePolicyDigest computes the canonical digest of the conformance
// policy set a report binds: the injection policy, the semantic policy, and
// the content-filter policy rules evaluated under them.
func ConformancePolicyDigest(injection InjectionConformancePolicy, semantic SemanticConformancePolicy, contentPolicies []PolicyRule) (string, error) {
	type policyBody struct {
		Injection InjectionConformancePolicy `json:"injection"`
		Semantic  SemanticConformancePolicy  `json:"semantic"`
		Content   []PolicyRule               `json:"content_policies"`
	}
	return DigestConformanceJSON(policyBody{
		Injection: injection,
		Semantic:  semantic,
		Content:   contentPolicies,
	})
}
