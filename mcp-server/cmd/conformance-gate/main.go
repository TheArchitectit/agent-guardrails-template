// Command conformance-gate is the required release status check for the
// release-gate conformance report contract (Spec 01/Spec 02, change
// `release-gate-conformance-reports`, RUN-06).
//
// It produces the version-bound conformance report — the real injection and
// semantic harnesses run over the declared corpora — retains it immutably in
// the report store under its content-addressed identity, and then evaluates
// the release gate (freshness, per-category bars, false-positive budgets,
// artifact completeness) over the RETAINED artifact. Exit codes:
//
//	0  gate passed (verified promotion may proceed)
//	1  gate blocked (named blockers are printed with the verdict)
//	2  the check itself failed (misconfiguration, unretrievable inputs)
//
// -verify-only skips production and runs the gate-time retrieval path alone:
// retrieve the retained report for the identity, verify its digest, evaluate.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/thearchitectit/guardrail-mcp/internal/guardrails"
)

func main() {
	var (
		revision   = flag.String("revision", "", "source revision the report binds (default: $GITHUB_SHA, else git rev-parse HEAD)")
		candidate  = flag.String("candidate", "", "release candidate (default: the VERSION file found above the working directory)")
		storeDir   = flag.String("store", "conformance-reports", "retention directory for the immutable report store")
		maxAge     = flag.Duration("max-age", 30*24*time.Hour, "report freshness window")
		profile    = flag.String("profile", "", "runtime profile (default: go/<version>/<os>-<arch>)")
		verifyOnly = flag.Bool("verify-only", false, "skip production; retrieve, verify, and gate the retained report")
	)
	flag.Parse()

	blocked, err := run(*revision, *candidate, *storeDir, *maxAge, *profile, *verifyOnly)
	if err != nil {
		fmt.Fprintf(os.Stderr, "conformance-gate: %v\n", err)
		os.Exit(2)
	}
	if blocked {
		os.Exit(1)
	}
}

// gateOutput is the machine-readable verdict surface.
type gateOutput struct {
	Guardrail      string                                `json:"guardrail"`
	Mode           string                                `json:"mode"`
	PreExisting    bool                                  `json:"pre_existing_report"`
	IdentityDigest string                                `json:"identity_digest"`
	Verdict        *guardrails.GateVerdict               `json:"verdict"`
	Report         *guardrails.ConformanceReportEnvelope `json:"report,omitempty"`
}

func run(revision, candidate, storeDir string, maxAge time.Duration, profile string, verifyOnly bool) (bool, error) {
	// --- Resolve the binding inputs (fail closed: nothing resolves, nothing runs) ---
	rev, err := resolveSourceRevision(revision)
	if err != nil {
		return false, err
	}
	cand, err := resolveCandidate(candidate)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(profile) == "" {
		profile = fmt.Sprintf("go/%s/%s-%s", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	}

	// --- The real harnesses ---
	pipeline, err := guardrails.NewPipeline(guardrails.DefaultPipelineConfig(), nil, &guardrails.DefaultAuditLogger{})
	if err != nil {
		return false, fmt.Errorf("build injection pipeline: %w", err)
	}
	classifier := guardrails.NewReferenceSemanticClassifier("")
	filter := guardrails.NewContentFilter(
		[]guardrails.SemanticClassifier{classifier}, nil,
		guardrails.WithCacheTTL(0),
	)

	injCorpus := guardrails.DefaultInjectionConformanceCorpus()
	semCorpus := guardrails.DefaultSemanticConformanceCorpus()
	injPolicy := guardrails.DefaultInjectionConformancePolicy()
	semPolicy := guardrails.DefaultSemanticConformancePolicy()

	policyDigest, err := guardrails.ConformancePolicyDigest(injPolicy, semPolicy, nil)
	if err != nil {
		return false, fmt.Errorf("policy digest: %w", err)
	}
	classifierConfigDigest, err := guardrails.DigestConformanceJSON(struct {
		Pipeline   guardrails.PipelineConfig `json:"pipeline"`
		Classifier string                    `json:"classifier"`
	}{guardrails.DefaultPipelineConfig(), classifier.Name()})
	if err != nil {
		return false, fmt.Errorf("classifier config digest: %w", err)
	}
	corpusVersion, err := guardrails.ConformanceCorpusVersion(injCorpus, semCorpus)
	if err != nil {
		return false, fmt.Errorf("corpus version: %w", err)
	}

	identity := guardrails.ReportIdentity{
		Candidate:              cand,
		SourceRevision:         rev,
		CorpusVersion:          corpusVersion,
		ClassifierID:           "reference-semantic",
		ClassifierVersion:      classifier.Name(),
		ClassifierConfigDigest: classifierConfigDigest,
		PolicyDigest:           policyDigest,
		RuntimeProfile:         profile,
	}

	ctx := context.Background()
	store := guardrails.NewReportStore(storeDir)

	var preExisting bool
	if !verifyOnly {
		inputs := guardrails.ConformanceReportInputs{
			Candidate:              cand,
			SourceRevision:         rev,
			ClassifierID:           identity.ClassifierID,
			ClassifierVersion:      identity.ClassifierVersion,
			ClassifierConfigDigest: classifierConfigDigest,
			PolicyDigest:           policyDigest,
			RuntimeProfile:         profile,
			InjectionCorpus:        injCorpus,
			SemanticCorpus:         semCorpus,
			InjectionPolicy:        injPolicy,
			SemanticPolicy:         semPolicy,
		}
		_, preExisting, err = guardrails.ProduceReleaseConformanceReport(ctx, pipeline, filter, inputs, store)
		if err != nil {
			return false, fmt.Errorf("produce conformance report: %w", err)
		}
		if preExisting {
			fmt.Fprintf(os.Stderr, "conformance-gate: a report is already retained for this identity; the gate evaluates the retained artifact (no overwrite)\n")
		}
	}

	// --- The required gate: retrieve, verify, evaluate ---
	policy := guardrails.DefaultReleaseGatePolicy()
	policy.MaxReportAge = maxAge
	verdict, env, err := guardrails.EvaluateReleaseGate(store, identity, policy, time.Now().UTC())
	if err != nil {
		return false, fmt.Errorf("evaluate release gate: %w", err)
	}

	mode := "produce-and-gate"
	if verifyOnly {
		mode = "verify-only"
	}
	out := gateOutput{
		Guardrail:      "conformance-release-gate",
		Mode:           mode,
		PreExisting:    preExisting,
		IdentityDigest: verdict.IdentityDigest,
		Verdict:        verdict,
	}
	if env != nil {
		out.Report = env
	}
	encoded, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return false, fmt.Errorf("encode verdict: %w", err)
	}
	fmt.Println(string(encoded))

	for _, b := range verdict.Blockers {
		fmt.Fprintf(os.Stderr, "BLOCKED [%s] %s\n", b.Code, b.Detail)
	}
	return !verdict.Passed, nil
}

// resolveSourceRevision resolves the source revision the report binds: the
// flag, then $GITHUB_SHA, then the checkout's HEAD. Nothing resolves, nothing
// runs — an unbound revision would retain a report bound to a claim.
func resolveSourceRevision(flagValue string) (string, error) {
	if v := strings.TrimSpace(flagValue); v != "" {
		return v, nil
	}
	if v := strings.TrimSpace(os.Getenv("GITHUB_SHA")); v != "" {
		return v, nil
	}
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("could not resolve source revision (no -revision, no $GITHUB_SHA, git rev-parse failed: %w)", err)
	}
	rev := strings.TrimSpace(string(out))
	if rev == "" {
		return "", fmt.Errorf("git rev-parse HEAD returned an empty revision")
	}
	return rev, nil
}

// resolveCandidate resolves the release candidate: the flag, then the VERSION
// file found by walking up from the working directory.
func resolveCandidate(flagValue string) (string, error) {
	if v := strings.TrimSpace(flagValue); v != "" {
		return v, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getwd: %w", err)
	}
	for i := 0; i < 8; i++ {
		candidatePath := filepath.Join(dir, "VERSION")
		data, err := os.ReadFile(candidatePath)
		if err == nil {
			version := strings.TrimSpace(string(data))
			if version != "" {
				return version, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("could not resolve release candidate (no -candidate and no non-empty VERSION file found)")
}
