package guardrails

// Conformance report retention and the release gate (Spec 01/Spec 02 — change
// `release-gate-conformance-reports`, RUN-06).
//
// The repository has conformance harnesses and a drift monitor, but harness
// results alone do not support a release verification claim: a claim needs a
// RETAINED, VERSION-BOUND REPORT that a required gate can retrieve and verify.
// This file implements the retention half of the contract:
//
//   - ReportIdentity binds a report to every input it attests over: release
//     candidate, source revision, corpus version, classifier identity/version/
//     configuration, policy digest, and runtime profile. Any input change
//     changes the identity digest, which invalidates the prior report
//     (version-bump invalidation at the promotion boundary).
//   - ConformanceReportEnvelope is the retained artifact: identity, the
//     measured payloads from the real harnesses, and content digests. The
//     report digest covers the payloads AND the generation timestamp, so a
//     tampered timestamp fails verification like a tampered rate does.
//   - ReportStore retains envelopes content-addressed under the identity
//     digest. Retention is IMMUTABLE: a second Retain for the same identity
//     is refused, never an overwrite. Load recomputes both digests; a missing
//     report is absent, an unreadable/unparsable one is unavailable, and a
//     digest mismatch is altered.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ReportIdentity is the full binding of a conformance report. Every field is
// required: a report that cannot name one of its inputs cannot be checked for
// staleness against it.
type ReportIdentity struct {
	// Candidate is the release candidate the report supports (e.g. "v3.8.21"
	// or a CI candidate label).
	Candidate string `json:"candidate"`
	// SourceRevision is the exact source revision the harnesses ran against.
	SourceRevision string `json:"source_revision"`
	// CorpusVersion is the content digest of the conformance corpora
	// (conformance corpus version is content-addressed, not a name that can
	// drift from the corpus it claims to describe).
	CorpusVersion string `json:"corpus_version"`
	// ClassifierID names the classifier that ran (identity, not version).
	ClassifierID string `json:"classifier_id"`
	// ClassifierVersion is the classifier/model version. Bumping it changes
	// the identity digest, which is how a version bump invalidates prior
	// claims: the gate looks up the NEW identity and finds no report.
	ClassifierVersion string `json:"classifier_version"`
	// ClassifierConfigDigest binds the classifier's configuration.
	ClassifierConfigDigest string `json:"classifier_config_digest"`
	// PolicyDigest binds the conformance policies (category bars, FP budgets)
	// and the content-filter policy set the run evaluated under.
	PolicyDigest string `json:"policy_digest"`
	// RuntimeProfile names the supported runtime the harnesses executed on.
	RuntimeProfile string `json:"runtime_profile"`
}

// identityFields enumerates the required binding fields in display order.
func (id ReportIdentity) fields() []struct{ name, value string } {
	return []struct{ name, value string }{
		{"candidate", id.Candidate},
		{"source_revision", id.SourceRevision},
		{"corpus_version", id.CorpusVersion},
		{"classifier_id", id.ClassifierID},
		{"classifier_version", id.ClassifierVersion},
		{"classifier_config_digest", id.ClassifierConfigDigest},
		{"policy_digest", id.PolicyDigest},
		{"runtime_profile", id.RuntimeProfile},
	}
}

// Validate refuses an identity that is missing any binding field.
func (id ReportIdentity) Validate() error {
	for _, f := range id.fields() {
		if strings.TrimSpace(f.value) == "" {
			return fmt.Errorf("conformance report identity is missing %s", f.name)
		}
	}
	return nil
}

// DigestConformanceJSON computes the canonical content digest of a value:
// sha256 over its deterministic JSON encoding, prefixed "sha256:". Struct
// field order is declaration order in encoding/json, so the encoding is
// deterministic for identical values.
func DigestConformanceJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal conformance digest body: %w", err)
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// Digest returns the content-addressed identity digest.
func (id ReportIdentity) Digest() (string, error) {
	return DigestConformanceJSON(id)
}

// ConformancePayload carries the measured outputs of the real harnesses.
// Both sections are required at gate time; a payload missing one is
// incomplete rather than partially passing.
type ConformancePayload struct {
	Injection *InjectionConformanceReport `json:"injection"`
	Semantic  *SemanticConformanceReport  `json:"semantic"`
}

// reportDigestBody is the digested region of an envelope: the payloads plus
// the generation timestamp. Binding GeneratedAt inside the digest means a
// tampered timestamp (e.g. backdated to defeat a freshness check) fails
// verification.
type reportDigestBody struct {
	GeneratedAt time.Time          `json:"generated_at"`
	Payload     ConformancePayload `json:"payload"`
}

// ConformanceReportEnvelope is the retained, content-addressed artifact.
type ConformanceReportEnvelope struct {
	Identity       ReportIdentity     `json:"identity"`
	IdentityDigest string             `json:"identity_digest"`
	ReportDigest   string             `json:"report_digest"`
	GeneratedAt    time.Time          `json:"generated_at"`
	Payload        ConformancePayload `json:"payload"`
}

// computeDigests fills the identity and report digests.
func (env *ConformanceReportEnvelope) computeDigests() error {
	idDigest, err := env.Identity.Digest()
	if err != nil {
		return err
	}
	bodyDigest, err := DigestConformanceJSON(reportDigestBody{
		GeneratedAt: env.GeneratedAt,
		Payload:     env.Payload,
	})
	if err != nil {
		return err
	}
	env.IdentityDigest = idDigest
	env.ReportDigest = bodyDigest
	return nil
}

// Verify recomputes both digests and compares them against the recorded
// values. It is called on retention (an unverified envelope is refused) and
// on every retrieval (gate time).
func (env *ConformanceReportEnvelope) Verify() error {
	if env == nil {
		return errors.New("conformance report envelope is nil")
	}
	if env.GeneratedAt.IsZero() {
		return errors.New("conformance report has no generated_at")
	}
	wantID, err := env.Identity.Digest()
	if err != nil {
		return err
	}
	if env.IdentityDigest != wantID {
		return fmt.Errorf("identity digest %s does not match the recomputed identity digest %s", env.IdentityDigest, wantID)
	}
	wantReport, err := DigestConformanceJSON(reportDigestBody{GeneratedAt: env.GeneratedAt, Payload: env.Payload})
	if err != nil {
		return err
	}
	if env.ReportDigest != wantReport {
		return fmt.Errorf("report digest %s does not match the recomputed payload digest %s", env.ReportDigest, wantReport)
	}
	return nil
}

// Retention sentinel errors. The gate maps them onto distinct block codes:
// absent, unavailable, and altered are different faults with different
// remedies, and collapsing them would hide the one that matters.
var (
	// ErrConformanceReportAbsent means no report is retained for the identity.
	ErrConformanceReportAbsent = errors.New("conformance report is absent")
	// ErrConformanceReportUnavailable means a report is retained but cannot be
	// read or parsed (I/O failure or corrupt bytes).
	ErrConformanceReportUnavailable = errors.New("conformance report is unavailable")
	// ErrConformanceReportAltered means the report parses but its recorded
	// digests do not match the recomputed ones (or its identity does not match
	// the requested identity).
	ErrConformanceReportAltered = errors.New("conformance report is altered")
	// ErrConformanceReportExists means a report is already retained for the
	// identity: immutable retention refuses the overwrite.
	ErrConformanceReportExists = errors.New("conformance report already retained for this identity")
)

// reportFilePattern constrains retained file names to the content-addressed
// shape, so a hostile identity digest can never traverse the store directory.
var reportFilePattern = regexp.MustCompile(`^sha256_[0-9a-f]{64}\.json$`)

// ReportStore is the immutable retention store. Envelopes live under the
// store directory as "<identity digest>.json" (the "sha256:" prefix rendered
// with an underscore). Retention is write-once: O_EXCL creation refuses an
// overwrite for the same identity.
type ReportStore struct {
	dir string
}

// NewReportStore creates a store rooted at dir. The directory is created on
// first retain.
func NewReportStore(dir string) *ReportStore {
	return &ReportStore{dir: dir}
}

// Dir returns the store's root directory.
func (s *ReportStore) Dir() string { return s.dir }

// pathFor resolves the content-addressed file name for an identity digest.
func (s *ReportStore) pathFor(identityDigest string) (string, error) {
	const prefix = "sha256:"
	if !strings.HasPrefix(identityDigest, prefix) || len(identityDigest) != len(prefix)+64 {
		return "", fmt.Errorf("identity digest %q is not a sha256:<64 hex> digest", identityDigest)
	}
	name := strings.Replace(identityDigest, prefix, "", 1)
	name = "sha256_" + name + ".json"
	if !reportFilePattern.MatchString(name) {
		return "", fmt.Errorf("identity digest %q does not resolve to a safe file name", identityDigest)
	}
	return filepath.Join(s.dir, name), nil
}

// Retain writes the envelope immutably under its identity digest. The envelope
// is verified before it is written (a store that accepts unverified bytes
// stores claims, not evidence) and an existing report for the same identity is
// refused rather than overwritten.
func (s *ReportStore) Retain(env *ConformanceReportEnvelope) error {
	if s == nil || s.dir == "" {
		return errors.New("report store has no directory")
	}
	if env == nil {
		return errors.New("conformance report envelope is nil")
	}
	if err := env.Verify(); err != nil {
		return fmt.Errorf("refusing to retain an unverified envelope: %w", err)
	}
	path, err := s.pathFor(env.IdentityDigest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("create report store directory: %w", err)
	}
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal conformance report: %w", err)
	}
	data = append(data, '\n')
	// O_EXCL: immutable retention. A crash mid-write can leave a partial
	// file, but a partial file fails closed at Load (unavailable), never
	// silently; the no-overwrite guarantee does not depend on the atomicity
	// of a single write.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrConformanceReportExists, path)
		}
		return fmt.Errorf("retain conformance report: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("write conformance report: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close conformance report: %w", err)
	}
	return nil
}

// Load retrieves and verifies the report retained for the identity. It
// distinguishes the three retrieval faults: absent (no file), unavailable
// (unreadable or unparsable), and altered (digest or identity mismatch).
func (s *ReportStore) Load(identity ReportIdentity) (*ConformanceReportEnvelope, error) {
	if s == nil || s.dir == "" {
		return nil, errors.New("report store has no directory")
	}
	if err := identity.Validate(); err != nil {
		return nil, err
	}
	digest, err := identity.Digest()
	if err != nil {
		return nil, err
	}
	path, err := s.pathFor(digest)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: no report retained for identity %s", ErrConformanceReportAbsent, digest)
		}
		return nil, fmt.Errorf("%w: %v", ErrConformanceReportUnavailable, err)
	}
	var env ConformanceReportEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("%w: retained report for identity %s does not parse: %v", ErrConformanceReportUnavailable, digest, err)
	}
	if err := env.Verify(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrConformanceReportAltered, err)
	}
	if env.IdentityDigest != digest {
		return nil, fmt.Errorf("%w: retained report names identity %s but was requested as %s", ErrConformanceReportAltered, env.IdentityDigest, digest)
	}
	if env.Identity != identity {
		return nil, fmt.Errorf("%w: retained report's identity fields do not match the requested identity", ErrConformanceReportAltered)
	}
	return &env, nil
}
