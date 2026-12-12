// spec: POLICY-AND-CONFORMANCE-01
package guardrails

// POLICY-AND-CONFORMANCE-01 - class-aware policy at the ACTION boundary.
//
// The bundle could express trust policy on INGESTED content (provenance_scan.go
// scans external text and blocks what the trust policy denies), but nothing
// connected provenance to an action an agent is about to take. That is the
// claim the requirement makes: "no destructive action SHALL be justified
// solely by third-party or unverifiable content". A scan that blocks text
// while the delete proceeds on the same text is a policy with no consumer.
//
// This file is the consumer. It is deliberately small and fail-closed:
//
//   - A destructive action is refused when EVERY justification it cites is
//     third-party (untrusted) or unverifiable (unknown, or an id the registry
//     cannot resolve). One first-party (trusted) justification is enough to
//     pass - the rule is about being justified SOLELY by third-party content.
//   - An action that cites no justification is not this policy's subject: it
//     carries the ordinary confirmation gate and nothing claims external
//     content as its grounds. That is a deliberate boundary, not a loophole:
//     a caller that hides its justifications is not "justified by" them.
//   - A refusal is an ESCALATION, not a silent drop: the decision names the
//     ids and their classes so the operator can see what tried to justify it.

import (
	"fmt"
	"sort"
	"strings"
)

// DestructiveActionKind names an action whose effect cannot be undone by the
// agent that requested it.
type DestructiveActionKind string

const (
	// DestructiveDeleteProject removes a project's configuration and teams.
	DestructiveDeleteProject DestructiveActionKind = "delete_project"
	// DestructiveDeleteFile removes a file the agent was asked to manage.
	DestructiveDeleteFile DestructiveActionKind = "delete_file"
)

// DestructiveAction is the action being authorized, named so a refusal can say
// what was refused rather than only that something was.
type DestructiveAction struct {
	Kind   DestructiveActionKind `json:"kind"`
	Target string                `json:"target"`
}

// ActionJustification is one piece of content a caller cites as the grounds
// for an action, with the provenance class resolved for it.
type ActionJustification struct {
	ProvenanceID string           `json:"provenance_id"`
	Source       string           `json:"source,omitempty"`
	TrustLevel   SourceTrustLevel `json:"trust_level"`
	Digest       string           `json:"digest,omitempty"`
}

// DestructiveDecision is the authorization verdict.
type DestructiveDecision struct {
	// Allowed is the only field an enforcement path may act on.
	Allowed bool `json:"allowed"`
	// Escalate is true whenever a refusal was caused by provenance: the
	// caller must hold and raise it, never retry it as a different action.
	Escalate bool `json:"escalate"`
	// Reason always says why, for both verdicts.
	Reason string `json:"reason"`
	// BlockedJustifiers names the ids a refusal rests on.
	BlockedJustifiers []string `json:"blocked_justifiers,omitempty"`
}

// AuthorizeDestructiveAction decides whether the cited justifications may
// carry a destructive action.
func AuthorizeDestructiveAction(action DestructiveAction, justifiers []ActionJustification) DestructiveDecision {
	if len(justifiers) == 0 {
		return DestructiveDecision{
			Allowed: true,
			Reason: fmt.Sprintf("%s on %q cites no justifying content; the confirmation gate applies",
				action.Kind, action.Target),
		}
	}

	var blocked []string
	thirdParty := 0
	for _, j := range justifiers {
		if j.TrustLevel == TrustLevelTrusted {
			return DestructiveDecision{
				Allowed: true,
				Reason: fmt.Sprintf("%s on %q is justified by first-party content %q",
					action.Kind, action.Target, j.ProvenanceID),
			}
		}
		thirdParty++
		blocked = append(blocked, fmt.Sprintf("%s(%s)", j.ProvenanceID, classOf(j.TrustLevel)))
	}
	sort.Strings(blocked)
	return DestructiveDecision{
		Allowed:           false,
		Escalate:          true,
		BlockedJustifiers: blocked,
		Reason: fmt.Sprintf("%s on %q is justified only by %s content: %s; "+
			"a destructive action may not rest on third-party or unverifiable content",
			action.Kind, action.Target, pluralClass(justifiers), strings.Join(blocked, ", ")),
	}
}

// ProvenanceLookup is the seam the action guard reads. Engine implements it;
// a test can supply a fake without constructing a whole engine.
type ProvenanceLookup interface {
	LookupProvenance(id string) (*ExternalScanResult, bool)
}

// AuthorizeDestructiveActionWithProvenance resolves citation ids through the
// provenance registry and then applies the rules above. An id that does not
// resolve is UNVERIFIABLE - it is never silently dropped, because a dropped
// citation would make an unverified justification look like no justification.
func AuthorizeDestructiveActionWithProvenance(lookup ProvenanceLookup, action DestructiveAction, ids []string) DestructiveDecision {
	justifiers := make([]ActionJustification, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if lookup == nil {
			justifiers = append(justifiers, ActionJustification{ProvenanceID: id, TrustLevel: TrustLevelUnknown})
			continue
		}
		scan, ok := lookup.LookupProvenance(id)
		if !ok || scan == nil || scan.Provenance == nil {
			justifiers = append(justifiers, ActionJustification{ProvenanceID: id, TrustLevel: TrustLevelUnknown})
			continue
		}
		justifiers = append(justifiers, ActionJustification{
			ProvenanceID: id,
			Source:       scan.Provenance.Source,
			TrustLevel:   scan.TrustLevel,
			Digest:       scan.Provenance.Hash,
		})
	}
	return AuthorizeDestructiveAction(action, justifiers)
}

// AuthorizeDestructiveAction is the Engine's consumer: it is what the tool
// handlers call, so the registry the ingest path wrote is the registry the
// action path reads.
func (e *Engine) AuthorizeDestructiveAction(action DestructiveAction, justificationIDs []string) DestructiveDecision {
	if e == nil {
		return AuthorizeDestructiveActionWithProvenance(nil, action, justificationIDs)
	}
	return AuthorizeDestructiveActionWithProvenance(e, action, justificationIDs)
}

func classOf(level SourceTrustLevel) string {
	switch level {
	case TrustLevelTrusted:
		return "trusted"
	case TrustLevelUntrusted:
		return "third-party"
	default:
		return "unverifiable"
	}
}

func pluralClass(justifiers []ActionJustification) string {
	seen := make(map[string]bool)
	var classes []string
	for _, j := range justifiers {
		c := classOf(j.TrustLevel)
		if !seen[c] {
			seen[c] = true
			classes = append(classes, c)
		}
	}
	sort.Strings(classes)
	return strings.Join(classes, "/")
}
