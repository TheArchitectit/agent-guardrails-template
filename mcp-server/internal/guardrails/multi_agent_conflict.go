// spec: tpl-46-conflict-resolution
package guardrails

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// AgentOutput is a single output from one agent in a parallel group.
type AgentOutput struct {
	AgentID  string   `json:"agent_id"`
	Output   string   `json:"output"`
	Priority int      `json:"priority"`
	Actions  []string `json:"actions,omitempty"`
}

// ConflictResult captures the resolution of parallel agent conflicts.
//
// Resolved is true only when the chosen strategy produced a definitive
// answer. Union reports Resolved only when the merged actions actually
// converged (all agents agreed on the same set of actions); otherwise it sets
// Partial=true to signal that the merge is a best-effort union, not a
// convergence. Priority resolution always picks the highest-priority agent,
// breaking ties deterministically by agent name.
type ConflictResult struct {
	Resolved         bool     `json:"resolved"`
	ResolvedOutput   string   `json:"resolved_output"`
	Conflicts        []string `json:"conflicts"`
	ResolutionMethod string   `json:"resolution_method"`
	Escalation       bool     `json:"escalation"`
	Partial          bool     `json:"partial,omitempty"`
	// InputDigests binds every input result to the resolution: one
	// "sha256:<hex>" per agent, computed over the agent id, the output text
	// and the sorted action set. A resolved output a reviewer cannot tie back
	// to the inputs it was chosen from is an assertion, not evidence — the
	// spec's conflict scenario names the input digests explicitly.
	InputDigests map[string]string `json:"input_digests,omitempty"`
}

// ResolveConflicts applies the chosen strategy to resolve parallel agent outputs.
func ResolveConflicts(outputs []AgentOutput, strategy ConflictStrategy) ConflictResult {
	result := ConflictResult{InputDigests: inputDigests(outputs)}
	if len(outputs) == 0 {
		result.Resolved = true
		result.ResolutionMethod = "none"
		return result
	}
	if len(outputs) == 1 {
		result.Resolved = true
		result.ResolvedOutput = outputs[0].Output
		result.ResolutionMethod = "single_source"
		return result
	}

	switch strategy {
	case ConflictPriority:
		result = resolveByPriority(outputs)
	case ConflictIntersection:
		result = resolveByIntersection(outputs)
	case ConflictUnion:
		result = resolveByUnion(outputs)
	case ConflictEscalate:
		result = resolveByEscalation(outputs)
	case ConflictMajority:
		result = resolveByMajority(outputs)
	default:
		result = resolveByPriority(outputs)
	}
	result.InputDigests = inputDigests(outputs)
	return result
}

// inputDigests returns one content digest per agent output. The digest is
// deterministic (sorted actions, fixed field order) so two runs over the same
// inputs agree, and it changes when any input changes — that is what makes it
// evidence rather than a decorated result. The output text is included, so
// two agents that produced identical text are still distinguishable by id.
func inputDigests(outputs []AgentOutput) map[string]string {
	if len(outputs) == 0 {
		return nil
	}
	out := make(map[string]string, len(outputs))
	for _, o := range outputs {
		actions := append([]string(nil), o.Actions...)
		sort.Strings(actions)
		h := sha256.New()
		fmt.Fprintf(h, "agent=%s\noutput=%s\nactions=%s",
			o.AgentID, o.Output, strings.Join(actions, ","))
		out[o.AgentID] = "sha256:" + hex.EncodeToString(h.Sum(nil))
	}
	return out
}

func resolveByPriority(outputs []AgentOutput) ConflictResult {
	sorted := make([]AgentOutput, len(outputs))
	copy(sorted, outputs)
	// Deterministic tie-break: for equal priority, pick the agent with the
	// lexicographically smallest name so the result is reproducible.
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Priority != sorted[j].Priority {
			return sorted[i].Priority > sorted[j].Priority
		}
		return sorted[i].AgentID < sorted[j].AgentID
	})
	return ConflictResult{
		Resolved:         true,
		ResolvedOutput:   sorted[0].Output,
		ResolutionMethod: string(ConflictPriority),
	}
}

func resolveByIntersection(outputs []AgentOutput) ConflictResult {
	actionCounts := make(map[string]int)
	for _, o := range outputs {
		seen := make(map[string]bool)
		for _, a := range o.Actions {
			if !seen[a] {
				actionCounts[a]++
				seen[a] = true
			}
		}
	}

	var agreed []string
	total := len(outputs)
	for action, count := range actionCounts {
		if count == total {
			agreed = append(agreed, action)
		}
	}
	sort.Strings(agreed)

	return ConflictResult{
		Resolved:         len(agreed) > 0,
		ResolvedOutput:   strings.Join(agreed, "\n"),
		ResolutionMethod: string(ConflictIntersection),
		Conflicts:        findConflictingActions(outputs, total),
	}
}

func resolveByUnion(outputs []AgentOutput) ConflictResult {
	seen := make(map[string]bool)
	var all []string
	total := len(outputs)
	// Count how many agents carry each action; union "converges" only when
	// every agent agreed on the exact same action set.
	actionCounts := make(map[string]int)
	for _, o := range outputs {
		local := make(map[string]bool)
		for _, a := range o.Actions {
			if !seen[a] {
				seen[a] = true
				all = append(all, a)
			}
			if !local[a] {
				local[a] = true
				actionCounts[a]++
			}
		}
	}
	sort.Strings(all)

	converged := len(all) > 0
	for _, count := range actionCounts {
		if count != total {
			converged = false
			break
		}
	}

	return ConflictResult{
		Resolved:         converged,
		Partial:          !converged,
		ResolvedOutput:   strings.Join(all, "\n"),
		ResolutionMethod: string(ConflictUnion),
	}
}

func resolveByEscalation(outputs []AgentOutput) ConflictResult {
	conflicts := findConflictingActions(outputs, len(outputs))
	return ConflictResult{
		Resolved:         false,
		ResolutionMethod: string(ConflictEscalate),
		Escalation:       true,
		Conflicts:        conflicts,
	}
}

func resolveByMajority(outputs []AgentOutput) ConflictResult {
	total := len(outputs)
	threshold := total/2 + 1
	actionCounts := make(map[string]int)
	for _, o := range outputs {
		seen := make(map[string]bool)
		for _, a := range o.Actions {
			if !seen[a] {
				actionCounts[a]++
				seen[a] = true
			}
		}
	}

	var majorityActions []string
	var conflicts []string
	for action, count := range actionCounts {
		if count >= threshold {
			majorityActions = append(majorityActions, action)
		} else {
			conflicts = append(conflicts, action)
		}
	}
	sort.Strings(majorityActions)
	sort.Strings(conflicts)

	// Also allow majority on identical Output strings when Actions are empty.
	if len(actionCounts) == 0 {
		outCounts := make(map[string]int)
		for _, o := range outputs {
			outCounts[o.Output]++
		}
		var winners []string
		for out, count := range outCounts {
			if count >= threshold {
				winners = append(winners, out)
			}
		}
		sort.Strings(winners)
		if len(winners) == 1 {
			return ConflictResult{
				Resolved:         true,
				ResolvedOutput:   winners[0],
				ResolutionMethod: string(ConflictMajority),
			}
		}
	}

	return ConflictResult{
		Resolved:         len(majorityActions) > 0,
		ResolvedOutput:   strings.Join(majorityActions, "\n"),
		ResolutionMethod: string(ConflictMajority),
		Conflicts:        conflicts,
	}
}

func findConflictingActions(outputs []AgentOutput, total int) []string {
	actionCounts := make(map[string]int)
	for _, o := range outputs {
		seen := make(map[string]bool)
		for _, a := range o.Actions {
			if !seen[a] {
				actionCounts[a]++
				seen[a] = true
			}
		}
	}

	var conflicts []string
	for action, count := range actionCounts {
		if count < total {
			conflicts = append(conflicts, action)
		}
	}
	sort.Strings(conflicts)
	return conflicts
}
