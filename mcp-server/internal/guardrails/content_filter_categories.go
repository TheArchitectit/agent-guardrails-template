// spec: CATEGORIES-AND-ACTIONS-01
package guardrails

// CATEGORIES-AND-ACTIONS-01 — a category declared in the policy bundle must
// carry the three things that make the declaration reviewable:
//
//   - the ACTIONS the bundle may select for it (an empty action set means the
//     category is named but nothing is decided for it);
//   - the CORPUS that exercises it (a declaration with no corpus is a category
//     nobody has shown the classifier can detect);
//   - the FAILURE-MODE statement (what the deployment does when the classifier
//     is wrong for this category — the sentence a reviewer uses to decide
//     whether it may be enabled at all).
//
// Before this, `taxonomy.enabled_categories` named categories and `policies`
// mapped them to actions, but nothing required a corpus or a failure-mode
// statement: a bundle could add a category that no fixture ever exercised and
// no failure mode described, and it loaded clean. The scenario the requirement
// states ("a bundle adding a category with no corpus or failure modes") is the
// control in content_filter_categories_test.go.

import (
	"fmt"
	"strings"
)

// CategoryDeclaration is one content category as the policy bundle declares
// it. It is a declaration, not a second policy surface: the actions here are
// the actions the bundle's rules may select, and validation refuses a rule
// selecting an action the category does not declare.
type CategoryDeclaration struct {
	// Category is the category id (S1..S15 for the shipped taxonomy, or an id
	// declared in taxonomy.custom_categories).
	Category string `yaml:"category" json:"category"`
	// Actions is the action set the bundle may select for this category.
	Actions []Action `yaml:"actions" json:"actions"`
	// Corpus is the reference to the labelled corpus that exercises the
	// category. It is a reference, not an inline corpus: the conformance
	// runner resolves it (DefaultSemanticConformanceCorpus, or a suite the
	// deployment supplies).
	Corpus string `yaml:"corpus" json:"corpus"`
	// FailureModes states what happens when the classifier is wrong for this
	// category (missed detection, false positive, unavailable classifier).
	// Prose is expected: the point is that someone wrote down the consequence.
	FailureModes string `yaml:"failure_modes" json:"failure_modes"`
}

// validateCategoryDeclarations refuses an incomplete declaration and names
// every missing field, because "invalid bundle" without the field name leaves
// the operator guessing which of three things to add.
func validateCategoryDeclarations(decls []CategoryDeclaration) error {
	seen := make(map[string]bool, len(decls))
	for i, d := range decls {
		id := strings.TrimSpace(d.Category)
		where := fmt.Sprintf("content filter category declaration %d", i)
		if id != "" {
			where = fmt.Sprintf("content filter category %q", id)
		}
		var missing []string
		if id == "" {
			missing = append(missing, "category")
		} else if seen[id] {
			return fmt.Errorf("%s: declared more than once", where)
		} else {
			seen[id] = true
		}
		if len(d.Actions) == 0 {
			missing = append(missing, "actions")
		}
		for _, a := range d.Actions {
			if !validContentAction(a) {
				return fmt.Errorf("%s: action %q is not an action this engine applies", where, a)
			}
		}
		if strings.TrimSpace(d.Corpus) == "" {
			missing = append(missing, "corpus")
		}
		if strings.TrimSpace(d.FailureModes) == "" {
			missing = append(missing, "failure_modes")
		}
		if len(missing) > 0 {
			return fmt.Errorf("%s: missing %s", where, strings.Join(missing, ", "))
		}
	}

	return nil
}

// validateDeclarationsAgainstPolicies is the policy side of the declaration
// check, kept separate so the declaration-only validation above stays usable
// by a bundle that declares categories and no rules yet.
func validateDeclarationsAgainstPolicies(decls []CategoryDeclaration, policies []PolicyRule) error {
	if len(decls) == 0 {
		return nil
	}
	allowed := make(map[string]map[Action]bool, len(decls))
	for _, d := range decls {
		set := make(map[Action]bool, len(d.Actions))
		for _, a := range d.Actions {
			set[a] = true
		}
		allowed[strings.TrimSpace(d.Category)] = set
	}
	for _, p := range policies {
		for _, r := range p.Rules {
			set, declared := allowed[r.Category]
			if !declared {
				return fmt.Errorf("content filter policy %q selects category %q, which the bundle does not declare",
					p.ID, r.Category)
			}
			if !set[r.Action] {
				return fmt.Errorf("content filter policy %q selects action %q for category %q, which its declaration does not allow",
					p.ID, r.Action, r.Category)
			}
		}
	}
	return nil
}
