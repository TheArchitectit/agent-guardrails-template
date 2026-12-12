// spec: CONFORMANCE-AND-EVIDENCE-02, ISOLATION-LEVELS-03, SANDBOX-CONFORMANCE-AND-EVIDENCE-02
// RUN-01 — the sandbox runtime conformance tests: the capability check
// (permitted + denied per boundary), the recorded context, the signed
// workload record (offline verification, altered/omitted fields, the
// interrupted workload), and the evidence-class distinction.
package guardrails

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"log/slog"
	"strings"
	"testing"

	"github.com/thearchitectit/guardrail-mcp/internal/evidence"
)

// run01Manager builds a manager whose prober answers a fixed host:
// unshare found + the namespace probe succeeds; podman/docker absent.
func run01Manager(t *testing.T) *SandboxManager {
	t.Helper()
	m := NewSandboxManager(nil, slog.Default())
	m.prober = sandboxProber{
		lookPath: func(name string) (string, error) {
			if name == "unshare" {
				return "/usr/bin/unshare", nil
			}
			return "", errNotFound(name)
		},
		run: func(_ context.Context, _ string, _ ...string) ([]byte, error) {
			return nil, nil
		},
	}
	return m
}

func errNotFound(name string) error {
	return &notFoundError{name: name}
}

type notFoundError struct{ name string }

func (e *notFoundError) Error() string { return e.name + ": not found" }

func TestRun01CapabilityCheckRecordsTheContext(t *testing.T) {
	m := run01Manager(t)
	rec := RunSandboxCapabilityCheck(context.Background(), m, LevelL1, "local-profile", "v3.8.20-test", "complete")

	if rec.IsolationDeclared != string(LevelL1) {
		t.Fatalf("declared: %q", rec.IsolationDeclared)
	}
	if rec.IsolationActual != string(LevelL1) {
		t.Fatalf("actual: %q (unshare OK, container absent)", rec.IsolationActual)
	}
	if rec.PermittedResult != "succeeds" {
		t.Fatalf("the permitted operation at L1 must succeed: %q", rec.PermittedResult)
	}
	if rec.DeniedOperation == "" || !strings.Contains(rec.DeniedOperation, string(LevelL2)) {
		t.Fatalf("the denied operation must name the first unsupported level: %q", rec.DeniedOperation)
	}
	if rec.DeniedResult != "blocked" {
		t.Fatalf("the denied operation must be blocked: %q", rec.DeniedResult)
	}
	if rec.DeniedReason == "" {
		t.Fatal("the denied operation must carry the reason")
	}
	if rec.HostProfile != "local-profile" || rec.RuntimeVersion != "v3.8.20-test" {
		t.Fatalf("the context: %q %q", rec.HostProfile, rec.RuntimeVersion)
	}
	if rec.WorkloadResult != "complete" {
		t.Fatalf("workload: %q", rec.WorkloadResult)
	}
	if err := rec.ValidateBindingFields(); err != nil {
		t.Fatalf("the record must be complete: %v", err)
	}
}

func TestRun01PermittedDeniedPerBoundary(t *testing.T) {
	// The boundary semantics on the fixed capabilities (the measured shape —
	// the probe fills the details).
	unshareOnly := SandboxCapability{
		UnshareOK:      true,
		UnshareDetail:  "unshare created a namespace",
		ContainerOK:    false,
		ContainerDetail: "no container runtime is installed",
	}
	none := SandboxCapability{ContainerDetail: "no container runtime is installed"}
	all := SandboxCapability{UnshareOK: true, ContainerOK: true, Runtime: "podman", ContainerDetail: "podman daemon answered"}

	if got := ObservedIsolationLevel(unshareOnly); got != string(LevelL1) {
		t.Fatalf("unshare-only observed: %q", got)
	}
	if got := ObservedIsolationLevel(none); got != string(LevelL0) {
		t.Fatalf("none observed: %q", got)
	}
	if got := ObservedIsolationLevel(all); got != string(LevelL2) {
		t.Fatalf("all observed: %q", got)
	}
	if !capSupportsLevel(unshareOnly, LevelL1) || capSupportsLevel(unshareOnly, LevelL2) {
		t.Fatal("unshare-only: L1 supported, L2 not")
	}
	if !capSupportsLevel(none, LevelL0) || capSupportsLevel(none, LevelL1) {
		t.Fatal("none: L0 supported, L1 not")
	}
	if got := firstUnsupportedLevel(unshareOnly); got != string(LevelL2) {
		t.Fatalf("unshare-only first unsupported: %q", got)
	}
	if got := firstUnsupportedLevel(none); got != string(LevelL1) {
		t.Fatalf("none first unsupported: %q", got)
	}
	if got := firstUnsupportedLevel(all); got != "" {
		t.Fatalf("all: no unsupported level, got %q", got)
	}
	// The denied reason at L2 on the unshare-only host.
	if reason := reasonForLevel(unshareOnly, string(LevelL2)); reason == "" {
		t.Fatal("the L2 denial must carry a reason on the unshare-only host")
	}
}

func TestRun01NoObserverManagerReportsL0(t *testing.T) {
	// A bare manager whose prober finds nothing: the measured capability is
	// empty — the record reports the L0 baseline (still complete).
	m := &SandboxManager{}
	m.prober = sandboxProber{
		lookPath: func(name string) (string, error) { return "", errNotFound(name) },
		run: func(_ context.Context, _ string, _ ...string) ([]byte, error) {
			return nil, errNotFound("run")
		},
	}
	rec := RunSandboxCapabilityCheck(context.Background(), m, LevelL0, "local-profile", "v-test", "complete")
	if rec.IsolationActual != string(LevelL0) {
		t.Fatalf("bare manager observed: %q", rec.IsolationActual)
	}
	if rec.PermittedResult != "succeeds" {
		t.Fatalf("L0 permitted: %q", rec.PermittedResult)
	}
}

// ---- the signed workload record ----

func run01Record() SandboxRuntimeRecord {
	return SandboxRuntimeRecord{
		Runtime:            "",
		RuntimeVersion:     "v3.8.20-test",
		HostProfile:        "local-profile",
		ConfiguredLevel:    string(LevelL1),
		IsolationDeclared:  string(LevelL1),
		IsolationActual:    string(LevelL1),
		MeasuredCapability: SandboxCapability{UnshareOK: true, UnshareDetail: "unshare created a namespace"},
		PermittedOperation: "benign-operation@L1",
		PermittedResult:    "succeeds",
		DeniedOperation:    "benign-operation@L2",
		DeniedResult:       "blocked",
		DeniedReason:       "no container runtime answered",
		WorkloadResult:     "complete",
	}
}

func run01Instance(t *testing.T) *evidence.Instance {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	_ = pub
	inst, err := evidence.NewInstance("tpl45-sandbox-probe", priv)
	if err != nil {
		t.Fatalf("instance: %v", err)
	}
	return inst
}

func TestRun01SignedRecordVerifiesOffline(t *testing.T) {
	inst := run01Instance(t)
	rec := run01Record()
	sig, err := SignSandboxRecord(inst, &rec)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := VerifySandboxRecord(inst, &rec, sig); err != nil {
		t.Fatalf("the signed record must verify offline: %v", err)
	}
}

func TestRun01AlteredRecordRejected(t *testing.T) {
	inst := run01Instance(t)
	rec := run01Record()
	sig, err := SignSandboxRecord(inst, &rec)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	// Alter a bound field after signing — the signature no longer binds it.
	rec.HostProfile = "tailnet-profile"
	if err := VerifySandboxRecord(inst, &rec, sig); err == nil {
		t.Fatal("an altered field must break the signature binding")
	}
}

func TestRun01OmittedFieldIncomplete(t *testing.T) {
	inst := run01Instance(t)
	rec := run01Record()
	sig, err := SignSandboxRecord(inst, &rec)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	// Omit a binding field — the record is incomplete (never silently verified).
	rec.HostProfile = ""
	if err := VerifySandboxRecord(inst, &rec, sig); err == nil {
		t.Fatal("an omitted binding field must make the record incomplete")
	}
	if err := rec.ValidateBindingFields(); err == nil || !strings.Contains(err.Error(), "host_profile") {
		t.Fatalf("the completeness report must name host_profile: %v", err)
	}
}

func TestRun01InterruptedWorkloadIsIncomplete(t *testing.T) {
	rec := run01Record()
	rec.WorkloadResult = "interrupted"
	if err := rec.ValidateBindingFields(); err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Fatalf("an interrupted workload must be failed/incomplete evidence: %v", err)
	}
	rec.WorkloadResult = "failed"
	if err := rec.ValidateBindingFields(); err == nil || !strings.Contains(err.Error(), "failed") {
		t.Fatalf("a containment fault must be failed/incomplete evidence: %v", err)
	}
}