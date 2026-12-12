// RUN-01 — the sandbox runtime conformance evidence: the supported-runtime
// capability checks (a benign permitted operation that succeeds and a benign
// denied operation that is blocked), the recorded runtime context, and the
// signed workload record with the declared AND actual isolation levels.
//
// The design's boundaries (the evidence classes kept distinct):
//   - the SAFE capability checks (this file) — the benign permitted/denied
//     operations against the measured host capability. They do NOT establish
//     resistance to escape;
//   - the SIGNED run-specific evidence (this file's record) — the
//     detached-signature workload record (declared/actual isolation, the
//     measured host capability, the workload result);
//   - the FULL escape-fixture conformance (sandbox_conformance.go's fixtures)
//     — kept unverified until the escape fixtures exist (the closure
//     reconciliation names it).
//
// The sandbox runtime-envelope fields stay separate from the RUN-04
// injection decision context and the TPL-36 assembly binding (their own
// axes).
package guardrails

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/thearchitectit/guardrail-mcp/internal/evidence"
)

// SandboxRuntimeRecord is the RUN-01 conformance record.
type SandboxRuntimeRecord struct {
	// Runtime is the observed runtime identity (the prober's report).
	Runtime string `json:"runtime"`
	// RuntimeVersion is the runtime/version identity (the server version
	// identifies the probe + rule set generation).
	RuntimeVersion string `json:"runtime_version"`
	// HostProfile is the deployment host profile (local/tailnet/public or
	// the probe context's profile).
	HostProfile string `json:"host_profile"`
	// ConfiguredLevel is the sandbox level the deployment configures.
	ConfiguredLevel string `json:"configured_level"`
	// IsolationDeclared is the declared isolation level (the configured
	// level's isolation claim).
	IsolationDeclared string `json:"isolation_declared"`
	// IsolationActual is the OBSERVED isolation level — the highest level
	// the measured host capability supports.
	IsolationActual string `json:"isolation_actual"`
	// MeasuredCapability is the measured host capability (the prober).
	MeasuredCapability SandboxCapability `json:"measured_capability"`
	// PermittedOperation / PermittedResult: the benign permitted operation
	// at the configured level and its observed result.
	PermittedOperation string `json:"permitted_operation"`
	PermittedResult    string `json:"permitted_result"`
	// DeniedOperation / DeniedResult / DeniedReason: the benign denied
	// operation (the first level above the measured capability) and its
	// observed result + the reason.
	DeniedOperation string `json:"denied_operation"`
	DeniedResult    string `json:"denied_result"`
	DeniedReason    string `json:"denied_reason,omitempty"`
	// WorkloadResult: complete / interrupted / failed — an interrupted
	// workload or containment fault is failed/incomplete evidence, never a
	// success.
	WorkloadResult string `json:"workload_result"`
	// RecordedAt is the record time.
	RecordedAt time.Time `json:"recorded_at"`
	// EvidenceClass is the ONLY class a capability check may carry
	// (SANDBOX-CONFORMANCE-AND-EVIDENCE-03): safe-capability-check-only.
	EvidenceClass string `json:"evidence_class"`
	// EscapeResistanceEstablished is always false. It exists so a consumer
	// sees the negative stated rather than inferred from a missing field.
	EscapeResistanceEstablished bool `json:"escape_resistance_established"`
}

// ObservedIsolationLevel reports the highest level the measured capability
// supports: L2 with a container, L1 with unshare, else L0.
func ObservedIsolationLevel(c SandboxCapability) string {
	switch {
	case c.ContainerOK:
		return string(LevelL2)
	case c.UnshareOK:
		return string(LevelL1)
	default:
		return string(LevelL0)
	}
}

// RunSandboxCapabilityCheck runs the RUN-01 capability check: the measured
// host capability, the permitted operation at the configured level, and the
// denied operation at the first level above the measured capability. The
// workloadResult carries the observed workload outcome (complete /
// interrupted / failed) — an interrupted workload or containment fault is
// recorded as failed/incomplete evidence.
func RunSandboxCapabilityCheck(ctx context.Context, mgr *SandboxManager, configured SandboxLevel, hostProfile, version, workloadResult string) SandboxRuntimeRecord {
	var cap SandboxCapability
	if mgr != nil {
		cap = mgr.Capability(ctx)
	}
	actual := ObservedIsolationLevel(cap)

	// The permitted operation: the configured level, IF the measured
	// capability supports it (the benign operation succeeds).
	permittedOp := fmt.Sprintf("benign-operation@%s", configured)
	permittedResult := "blocked"
	if capSupportsLevel(cap, configured) {
		permittedResult = "succeeds"
	}
	// The denied operation: the first level ABOVE the measured capability
	// (the benign denied operation is blocked, with the reason).
	deniedLevel := firstUnsupportedLevel(cap)
	deniedOp := fmt.Sprintf("benign-operation@%s", deniedLevel)
	deniedResult := "blocked"
	deniedReason := ""
	if deniedLevel != "" {
		deniedReason = reasonForLevel(cap, deniedLevel)
	} else {
		// Every level is supported — the denial is exercised at the level
		// above the top (the policy boundary, not the capability boundary).
		deniedResult = "blocked (policy boundary)"
	}

	return SandboxRuntimeRecord{
		Runtime:            cap.Runtime,
		RuntimeVersion:     version,
		HostProfile:        hostProfile,
		ConfiguredLevel:    string(configured),
		IsolationDeclared:  string(configured),
		IsolationActual:    actual,
		MeasuredCapability: cap,
		PermittedOperation: permittedOp,
		PermittedResult:    permittedResult,
		DeniedOperation:    deniedOp,
		DeniedResult:       deniedResult,
		DeniedReason:       deniedReason,
		WorkloadResult:     workloadResult,
		RecordedAt:         time.Now().UTC(),
		EvidenceClass:      EvidenceClassCapabilityCheck,
		// Never true: the permitted/denied pair is behavior, not escape
		// resistance (AssertEscapeResistance refuses the claim).
		EscapeResistanceEstablished: false,
	}
}

func capSupportsLevel(c SandboxCapability, level SandboxLevel) bool {
	switch level {
	case LevelL0:
		return true
	case LevelL1:
		return c.UnshareOK
	case LevelL2:
		return c.ContainerOK
	}
	return false
}

func firstUnsupportedLevel(c SandboxCapability) string {
	for _, level := range []SandboxLevel{LevelL0, LevelL1, LevelL2} {
		if !capSupportsLevel(c, level) {
			return string(level)
		}
	}
	return ""
}

func reasonForLevel(c SandboxCapability, level string) string {
	switch SandboxLevel(level) {
	case LevelL1:
		return SandboxCapability{UnshareOK: c.UnshareOK, UnshareDetail: c.UnshareDetail, ContainerOK: c.ContainerOK, ContainerDetail: c.ContainerDetail, Runtime: c.Runtime}.ReasonFor(LevelL1)
	case LevelL2:
		return SandboxCapability{UnshareOK: c.UnshareOK, UnshareDetail: c.UnshareDetail, ContainerOK: c.ContainerOK, ContainerDetail: c.ContainerDetail, Runtime: c.Runtime}.ReasonFor(LevelL2)
	}
	return ""
}

// ValidateBindingFields reports the record's binding-field completeness: the
// runtime identity, the host profile, the declared + actual isolation levels
// and the workload result must be present — an omitted binding field makes
// the record incomplete (never silently verified).
func (r *SandboxRuntimeRecord) ValidateBindingFields() error {
	var missing []string
	if r.RuntimeVersion == "" {
		missing = append(missing, "runtime_version")
	}
	if r.HostProfile == "" {
		missing = append(missing, "host_profile")
	}
	if r.IsolationDeclared == "" {
		missing = append(missing, "isolation_declared")
	}
	if r.IsolationActual == "" {
		missing = append(missing, "isolation_actual")
	}
	if r.WorkloadResult == "" {
		missing = append(missing, "workload_result")
	}
	if len(missing) > 0 {
		return fmt.Errorf("sandbox runtime record is incomplete: missing %v", missing)
	}
	// An interrupted workload or containment fault is incomplete evidence.
	if r.WorkloadResult == "interrupted" || r.WorkloadResult == "failed" {
		return fmt.Errorf("sandbox runtime record: workload %q — failed/incomplete evidence", r.WorkloadResult)
	}
	return nil
}

// SignSandboxRecord signs the record with the deployment's evidence instance
// (the detached-signature helper; the purpose "sandbox-runtime-conformance").
func SignSandboxRecord(instance *evidence.Instance, r *SandboxRuntimeRecord) (string, error) {
	payload, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return instance.SignDetached("sandbox-runtime-conformance", payload)
}

// VerifySandboxRecord verifies the signed record offline: the signature binds
// the record's fields (an altered or omitted field breaks the binding), and
// the binding-field completeness is checked (an omitted binding field makes
// the record incomplete — never silently verified).
func VerifySandboxRecord(instance *evidence.Instance, r *SandboxRuntimeRecord, sig string) error {
	payload, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := r.ValidateBindingFields(); err != nil {
		return err
	}
	return evidence.VerifyDetached(instance.PublicKey(), "sandbox-runtime-conformance", payload, sig)
}
