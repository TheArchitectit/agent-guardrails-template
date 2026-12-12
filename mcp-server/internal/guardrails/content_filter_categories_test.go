// spec: CATEGORIES-AND-ACTIONS-01
package guardrails

// The control for CATEGORIES-AND-ACTIONS-01: a bundle that adds a category
// must declare its action set, a corpus reference and a failure-mode
// statement, and validation must FAIL naming whatever is missing.
//
// These cases drive the REAL validator (ContentFilterConfig.Validate) and the
// REAL loader (LoadContentConfig over a file on disk) - not a copy of the
// rule - so deleting the check turns them red rather than leaving a test that
// asserts the function still exists.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func completeCategory() CategoryDeclaration {
	return CategoryDeclaration{
		Category:     "S7",
		Actions:      []Action{ActionBlock, ActionRedact},
		Corpus:       "DefaultSemanticConformanceCorpus",
		FailureModes: "missed detection leaks the protected value; a false positive blocks a benign read and is reported as an escalation",
	}
}

func TestCategoryDeclarationMissingCorpusAndFailureModesIsRefused(t *testing.T) {
	cfg := DefaultFilterConfig()
	cfg.Categories = []CategoryDeclaration{{
		Category: "S7",
		Actions:  []Action{ActionBlock},
		// no corpus, no failure-modes statement
	}}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("a category with no corpus and no failure-mode statement was accepted; " +
			"the requirement says it SHALL be invalid")
	}
	for _, field := range []string{"corpus", "failure_modes"} {
		if !strings.Contains(err.Error(), field) {
			t.Errorf("the refusal does not name %q; an operator cannot tell what to add: %v", field, err)
		}
	}
}

func TestCategoryDeclarationMissingActionsIsRefused(t *testing.T) {
	cfg := DefaultFilterConfig()
	cat := completeCategory()
	cat.Actions = nil
	cfg.Categories = []CategoryDeclaration{cat}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "actions") {
		t.Fatalf("a category with no action set was accepted (err=%v); an empty action set "+
			"names a category nothing decides for", err)
	}
}

func TestCategoryDeclarationCompleteIsAccepted(t *testing.T) {
	cfg := DefaultFilterConfig()
	cfg.Categories = []CategoryDeclaration{completeCategory()}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("a complete declaration was refused: %v", err)
	}
}

func TestCategoryDeclarationRejectsInvalidAction(t *testing.T) {
	cfg := DefaultFilterConfig()
	cat := completeCategory()
	cat.Actions = []Action{Action("escalate-nowhere")}
	cfg.Categories = []CategoryDeclaration{cat}
	if err := cfg.Validate(); err == nil {
		t.Fatal("an action the engine cannot apply was accepted in a category declaration")
	}
}

func TestCategoryDeclarationDuplicateIsRefused(t *testing.T) {
	cfg := DefaultFilterConfig()
	cfg.Categories = []CategoryDeclaration{completeCategory(), completeCategory()}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "declared more than once") {
		t.Fatalf("a duplicate declaration was accepted (err=%v); two declarations of one "+
			"category have no merge order", err)
	}
}

func TestPolicyMayNotSelectAnUndeclaredCategory(t *testing.T) {
	cfg := DefaultFilterConfig()
	cfg.Categories = []CategoryDeclaration{completeCategory()}
	cfg.Policies = []PolicyRule{{
		ID:    "p1",
		Rules: []PolicyDetail{{Category: "S9", Action: ActionBlock}},
	}}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "S9") {
		t.Fatalf("a policy selecting an undeclared category was accepted (err=%v); the "+
			"declaration is not the authority it claims to be", err)
	}
}

func TestPolicyMayNotSelectAnActionTheDeclarationDisallows(t *testing.T) {
	cfg := DefaultFilterConfig()
	cat := completeCategory()
	cat.Actions = []Action{ActionBlock} // not warn
	cfg.Categories = []CategoryDeclaration{cat}
	cfg.Policies = []PolicyRule{{
		ID:    "p1",
		Rules: []PolicyDetail{{Category: "S7", Action: ActionWarn}},
	}}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "does not allow") {
		t.Fatalf("a policy selecting an action the declaration disallows was accepted (err=%v)", err)
	}
}

// The loader path: the documented `content_filter:` block with a `categories:`
// list must load (strict known-fields decoding refuses any key the section
// struct does not declare), and an incomplete category must fail at LOAD, not
// at some later evaluation.
func TestLoadContentConfigReadsCategoryDeclarations(t *testing.T) {
	good := `
content_filter:
  enabled: true
  categories:
    - category: S7
      actions: [block, redact]
      corpus: DefaultSemanticConformanceCorpus
      failure_modes: "a miss leaks the protected value"
`
	dir := t.TempDir()
	path := filepath.Join(dir, "good.yaml")
	if err := os.WriteFile(path, []byte(good), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := LoadContentConfig(path)
	if err != nil {
		t.Fatalf("a complete category block did not load: %v", err)
	}
	if len(cfg.Categories) != 1 || cfg.Categories[0].Corpus == "" {
		t.Fatalf("the loader dropped the declaration: %+v", cfg.Categories)
	}

	bad := `
content_filter:
  enabled: true
  categories:
    - category: S7
      actions: [block]
`
	badPath := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(badPath, []byte(bad), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if _, err := LoadContentConfig(badPath); err == nil ||
		!strings.Contains(err.Error(), "corpus") {
		t.Fatalf("an incomplete category loaded (err=%v); validation at load is the seam "+
			"that keeps a half-declared category out of the running engine", err)
	}
}
