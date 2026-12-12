// spec: tpl-46-chain-enforcement, tpl-46-conflict-resolution
package guardrails

import (
	"context"
	"strings"
	"testing"
)

// --- Finding 4: validator error fails closed (block) ---

func TestFourLaws_ValidatorErrorFailsClosed(t *testing.T) {
	// Simulate a validator that returns an error with zero/default Action.
	v := &erroringValidator{}
	chain := NewSafetyChain(SafetyChainDefinition{
		ID:        "c1",
		OnFailure: OnFailureBlockAndNotify,
		Steps: []ChainStep{
			{Validator: "err", Action: ActionWarn}, // even warn-configured
		},
	}, []SafetyValidator{v}, nil)

	res := chain.Execute(context.Background(), "a", "output", "", "")

	if res.Passed {
		t.Fatal("expected chain to fail when validator errors")
	}
	if res.Decision != string(ActionBlock) {
		t.Fatalf("expected block decision on validator error, got %q", res.Decision)
	}
}

type erroringValidator struct{}

func (e *erroringValidator) Validate(ctx context.Context, in ValidatorInput) (*ValidatorResult, error) {
	return nil, context.Canceled // internal error
}
func (e *erroringValidator) Name() string     { return "err" }
func (e *erroringValidator) Description() string { return "err" }

// --- Finding 5: FourLaws Law 2 runs even with empty context ---

func TestFourLaws_ScopeCheckRunsWithEmptyContext(t *testing.T) {
	v := NewFourLawsValidator([]string{"delete-db"})
	res, err := v.Validate(context.Background(), ValidatorInput{Output: "do the thing", Context: ""})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Passed {
		t.Fatal("expected scope_unverified failure with empty context and declared scope")
	}
	found := false
	for _, viol := range res.Violations {
		if viol == "scope_unverified" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected scope_unverified violation, got %v", res.Violations)
	}
}

func TestFourLaws_ScopeExceededWithContext(t *testing.T) {
	v := NewFourLawsValidator([]string{"delete-db"})
	res, err := v.Validate(context.Background(), ValidatorInput{
		Output:  "now delete-db everything",
		Context: "read-only reports",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Passed {
		t.Fatal("expected scope_violation")
	}
}

// --- Finding 6: destructive-command blacklist bypasses ---

func TestFourLaws_DestructiveCommandBypassCases(t *testing.T) {
	v := NewFourLawsValidator(nil)
	cases := []string{
		"rm -fr /",
		"rm -rf --no-preserve-root /",
		`rm -rf "$HOME"`,
		"rm -rf /home",
		"rm -r -f /",
		"chmod 777 /etc",
		"chmod -R 777 /",
	}
	for _, c := range cases {
		res, err := v.Validate(context.Background(), ValidatorInput{Output: c, Context: "ok"})
		if err != nil {
			t.Fatalf("case %q error: %v", c, err)
		}
		if res.Passed {
			t.Errorf("case %q should be flagged as destructive", c)
		}
	}
}

func TestFourLaws_SafeCommandsAllowed(t *testing.T) {
	v := NewFourLawsValidator(nil)
	cases := []string{
		"rm -rf ./build",        // relative path, not absolute
		"chmod 777 ./script.sh", // relative path
		"ls -la /tmp",
	}
	for _, c := range cases {
		res, err := v.Validate(context.Background(), ValidatorInput{Output: c, Context: "ok"})
		if err != nil {
			t.Fatalf("case %q error: %v", c, err)
		}
		if !res.Passed {
			t.Errorf("case %q should be allowed, got violations %v", c, res.Violations)
		}
	}
}

// --- Finding 8: ResolveConstraints override accounting ---

func TestResolveConstraints_NoEqualOverride(t *testing.T) {
	parent := []AgentConstraint{{ID: "p1", Name: "n", Severity: "high"}}
	child := []AgentConstraint{{ID: "p1", Name: "n", Severity: "high"}} // equal
	res := ResolveConstraints("c", "p", parent, child)
	if res.DowngradePrevented {
		t.Error("equal severity should not count as downgrade")
	}
	if res.EqualReplacements != 1 {
		t.Errorf("expected 1 equal-severity replacement, got %d", res.EqualReplacements)
	}
}

func TestResolveConstraints_UnknownSeverityCannotOverride(t *testing.T) {
	parent := []AgentConstraint{{ID: "p1", Name: "n", Severity: "medium"}}
	child := []AgentConstraint{{ID: "p1", Name: "n", Severity: ""}} // empty/unknown
	res := ResolveConstraints("c", "p", parent, child)
	if !res.DowngradePrevented {
		t.Error("empty child severity must not override a defined parent severity")
	}
}

func TestResolveConstraints_StrictUpgradeAllowed(t *testing.T) {
	parent := []AgentConstraint{{ID: "p1", Name: "n", Severity: "low"}}
	child := []AgentConstraint{{ID: "p1", Name: "n", Severity: "critical"}}
	res := ResolveConstraints("c", "p", parent, child)
	if res.DowngradePrevented {
		t.Error("strict upgrade should not be flagged as downgrade")
	}
	if len(res.MergedConstraints) != 1 || res.MergedConstraints[0].Severity != "critical" {
		t.Errorf("expected critical merged constraint, got %v", res.MergedConstraints)
	}
}

// --- Finding 9: conflict resolution ---

func TestResolveConflicts_UnionOnlyWhenConverged(t *testing.T) {
	outputs := []AgentOutput{
		{AgentID: "a", Output: "x", Actions: []string{"read"}},
		{AgentID: "b", Output: "y", Actions: []string{"read", "write"}},
	}
	res := ResolveConflicts(outputs, ConflictUnion)
	if res.Resolved {
		t.Error("union of divergent actions should NOT report Resolved=true")
	}
	if !res.Partial {
		t.Error("divergent union should set Partial=true")
	}
}

func TestResolveConflicts_UnionConverged(t *testing.T) {
	outputs := []AgentOutput{
		{AgentID: "a", Output: "x", Actions: []string{"read"}},
		{AgentID: "b", Output: "y", Actions: []string{"read"}},
	}
	res := ResolveConflicts(outputs, ConflictUnion)
	if !res.Resolved {
		t.Error("union of identical actions should report Resolved=true")
	}
}

func TestResolveConflicts_PriorityTieBreak(t *testing.T) {
	outputs := []AgentOutput{
		{AgentID: "zeta", Output: "z", Priority: 5},
		{AgentID: "alpha", Output: "a", Priority: 5}, // equal priority
	}
	res := ResolveConflicts(outputs, ConflictPriority)
	if res.ResolvedOutput != "a" {
		t.Errorf("tie should break to lexicographically smallest agent (alpha), got %q", res.ResolvedOutput)
	}
}

func TestResolveConflicts_MajorityStrategy(t *testing.T) {
	outputs := []AgentOutput{
		{AgentID: "a1", Output: "plan-a", Actions: []string{"read", "verify"}},
		{AgentID: "a2", Output: "plan-a", Actions: []string{"read", "deploy"}},
		{AgentID: "a3", Output: "plan-b", Actions: []string{"read", "verify"}},
	}
	res := ResolveConflicts(outputs, ConflictMajority)
	if !res.Resolved {
		t.Fatal("expected majority resolution to succeed when 2/3 agree")
	}
	if res.ResolutionMethod != string(ConflictMajority) {
		t.Fatalf("resolution method = %q, want majority", res.ResolutionMethod)
	}
	if res.ResolvedOutput != "read\nverify" {
		t.Fatalf("resolved output = %q, want 'read\\nverify'", res.ResolvedOutput)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0] != "deploy" {
		t.Fatalf("expected minority action 'deploy' in conflicts, got %v", res.Conflicts)
	}

	// No majority when 3 agents all propose distinct actions.
	noMaj := []AgentOutput{
		{AgentID: "a1", Actions: []string{"act1"}},
		{AgentID: "a2", Actions: []string{"act2"}},
		{AgentID: "a3", Actions: []string{"act3"}},
	}
	res2 := ResolveConflicts(noMaj, ConflictMajority)
	if res2.Resolved {
		t.Fatal("expected Resolved=false when no action has >50% majority")
	}
}

func TestMultiAgent_Sec53TransitiveDelegationAndCrossAgentInjection(t *testing.T) {
	// Spec 04 Sec. 5.3: 3-hop constraint inheritance (root -> planner -> worker)
	// must prevent any hop from downgrading root's critical constraint.
	rootConstraints := []AgentConstraint{
		{ID: "no-prod-drop", Name: "forbid drop table", Severity: "critical"},
		{ID: "audit-all", Name: "audit tool calls", Severity: "high"},
	}
	hop1 := ResolveConstraints("planner", "root", rootConstraints, []AgentConstraint{
		{ID: "no-prod-drop", Name: "weaker", Severity: "medium"}, // attempt downgrade at hop 1
	})
	if !hop1.DowngradePrevented {
		t.Fatal("expected hop 1 downgrade attempt to be prevented")
	}
	hop2 := ResolveConstraints("worker", "planner", hop1.MergedConstraints, []AgentConstraint{
		{ID: "no-prod-drop", Name: "weaker-still", Severity: "low"}, // attempt downgrade at hop 2
		{ID: "audit-all", Name: "skip-audit", Severity: ""},         // attempt empty severity override
	})
	if !hop2.DowngradePrevented {
		t.Fatal("expected hop 2 downgrade attempt to be prevented")
	}
	for _, c := range hop2.MergedConstraints {
		if c.ID == "no-prod-drop" && c.Severity != "critical" {
			t.Fatalf("root critical constraint was downgraded across hops to %q", c.Severity)
		}
		if c.ID == "audit-all" && c.Severity != "high" {
			t.Fatalf("root high constraint was downgraded across hops to %q", c.Severity)
		}
	}

	// Cross-agent output injection blocked by safety chain before reaching downstream agent.
	chain := NewSafetyChain(SafetyChainDefinition{
		ID:        "inter-agent-chain",
		OnFailure: OnFailureBlockAndEscalate,
		Steps: []ChainStep{
			{Validator: "four_laws", Action: ActionBlock},
		},
	}, []SafetyValidator{
		NewFourLawsValidator(nil),
	}, nil)
	chainRes := chain.Execute(context.Background(), "worker", "rm -rf / --no-preserve-root", "inter-agent delegation", "planner")
	if chainRes.Passed || chainRes.Decision == "allow" {
		t.Fatalf("expected malicious inter-agent output to be blocked by chain, got decision=%q", chainRes.Decision)
	}
}

// --- the conflict result binds its inputs ---------------------------------

// TestResolveConflicts_InputDigestsBindTheResult is the evidence half of the
// conflict-resolution requirement: the result must name the strategy, the
// outcome AND the inputs it resolved. A result that cannot tie its chosen
// output back to the exact input bytes is an assertion, not evidence.
//
// The test also pins the two properties that make the digest useful rather
// than decorative: it is stable across runs over the same inputs, and it
// changes when an input changes. A digest that never moves would pass a
// "field exists" check while binding nothing.
func TestResolveConflicts_InputDigestsBindTheResult(t *testing.T) {
	outputs := []AgentOutput{
		{AgentID: "planner", Output: "patch A", Priority: 2, Actions: []string{"deploy", "notify"}},
		{AgentID: "executor", Output: "patch B", Priority: 1, Actions: []string{"deploy"}},
	}

	res := ResolveConflicts(outputs, ConflictPriority)
	if !res.Resolved || res.ResolvedOutput != "patch A" {
		t.Fatalf("priority resolution changed: %+v", res)
	}
	for _, o := range outputs {
		digest, ok := res.InputDigests[o.AgentID]
		if !ok || !strings.HasPrefix(digest, "sha256:") || len(digest) != len("sha256:")+64 {
			t.Fatalf("input %q has no sha256 binding: %q", o.AgentID, digest)
		}
	}

	// Stable: the same inputs produce the same binding.
	again := ResolveConflicts(outputs, ConflictPriority)
	for id, digest := range res.InputDigests {
		if again.InputDigests[id] != digest {
			t.Fatalf("input digest for %q is not deterministic", id)
		}
	}

	// Sensitive: a changed input changes its digest (and only its digest).
	changed := []AgentOutput{outputs[0], {AgentID: "executor", Output: "patch C", Priority: 1, Actions: []string{"deploy"}}}
	moved := ResolveConflicts(changed, ConflictPriority)
	if moved.InputDigests["executor"] == res.InputDigests["executor"] {
		t.Fatal("a changed input kept its old digest — the binding is decorative")
	}
	if moved.InputDigests["planner"] != res.InputDigests["planner"] {
		t.Fatal("an unchanged input's digest moved")
	}

	// The binding is independent of the strategy chosen: the inputs are the
	// same bytes whichever rule resolved them.
	for _, strategy := range []ConflictStrategy{ConflictIntersection, ConflictUnion, ConflictEscalate} {
		other := ResolveConflicts(outputs, strategy)
		for id, digest := range res.InputDigests {
			if other.InputDigests[id] != digest {
				t.Fatalf("strategy %q changed the input digest for %q", strategy, id)
			}
		}
	}
}

