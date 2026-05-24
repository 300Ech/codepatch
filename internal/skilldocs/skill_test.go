package skilldocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readSkillFile(t *testing.T, filename string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("../../codepatch-skill", filename))
	if err != nil {
		t.Fatalf("Failed to read %s: %v", filename, err)
	}
	return string(content)
}

func readReadme(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("Failed to read README.md: %v", err)
	}
	return string(content)
}

func TestSkillTxtForbidsExecutions(t *testing.T) {
	content := readSkillFile(t, "skill.txt")
	
	forbidden := []string{
		"run `git apply`",
		"run raw patch commands",
		"run `codepatch apply` unless the user explicitly asks to apply",
		"run `codepatch verify` unless the user explicitly asks to verify",
		"run Gradle",
		"tests",
		"run builds",
		"modify source files directly",
	}

	for _, f := range forbidden {
		if !strings.Contains(content, f) {
			t.Errorf("skill.txt does not forbid: %s", f)
		}
	}
}

func TestIntentRouterDefinitions(t *testing.T) {
	content := readSkillFile(t, "intent-router.txt")
	
	if !strings.Contains(content, "no patch unless explicit patch intent exists") {
		t.Errorf("intent-router.txt missing rule for investigation intent")
	}
	if !strings.Contains(content, "generate patch only") {
		t.Errorf("intent-router.txt missing rule for patch intent")
	}
	if !strings.Contains(content, "run only `codepatch apply` for explicit apply intent") {
		t.Errorf("intent-router.txt missing rule for apply intent")
	}
	if !strings.Contains(content, "run only `codepatch verify` for explicit verify intent") {
		t.Errorf("intent-router.txt missing rule for verify intent")
	}
	if !strings.Contains(content, "fix it") {
		t.Errorf("intent-router.txt missing 'fix it' mapping")
	}
	if !strings.Contains(content, "fix and apply") {
		t.Errorf("intent-router.txt missing 'fix and apply' mapping")
	}
	if !strings.Contains(content, "Apply and verify execution must go through codepatch only and require explicit user intent.") {
		t.Errorf("intent-router.txt missing codepatch-only execution rule")
	}
}

func TestOutputModeRules(t *testing.T) {
	content := readSkillFile(t, "output-mode-rules.txt")
	if !strings.Contains(content, "Compact mode is default and mandatory") {
		t.Errorf("output-mode-rules.txt does not enforce compact mode by default")
	}
	if !strings.Contains(content, "Verbose mode:") {
		t.Errorf("output-mode-rules.txt does not define verbose mode")
	}
	if !strings.Contains(content, "Only if user explicitly says:") {
		t.Errorf("output-mode-rules.txt does not restrict verbose mode")
	}
	if !strings.Contains(content, "Detailed reports belong in `.codepatch/ai-generated/`.") {
		t.Errorf("output-mode-rules.txt does not require detailed report artifacts")
	}
}

func TestPatchGenerationRules(t *testing.T) {
	content := readSkillFile(t, "patch-generation-rules.txt")
	rules := []string{
		"valid unified git diff",
		"diff --git",
		"no markdown",
		"no prose",
		"no unrelated refactors",
	}

	for _, rule := range rules {
		if !strings.Contains(strings.ToLower(content), strings.ToLower(rule)) {
			t.Errorf("patch-generation-rules.txt does not contain rule: %s", rule)
		}
	}
}

func TestReadmeSingleSourceOfTruth(t *testing.T) {
	content := readReadme(t)
	sections := []string{
		"Single Source of Truth",
		"AI skill",
		"codepatch CLI",
		"Human",
	}

	for _, sec := range sections {
		if !strings.Contains(content, sec) {
			t.Errorf("README.md does not contain required section: %s", sec)
		}
	}
}

func TestReadmeNegativeAssertions(t *testing.T) {
	content := readReadme(t)
	required := []string{
		"The codepatch workflow uses compact mode by default.",
		"The AI should not narrate investigation or execution.",
		"Detailed reports are saved as artifacts.",
		"artifact path",
		"likely cause",
		"next command/action",
	}
	for _, want := range required {
		if !strings.Contains(content, want) {
			t.Errorf("README.md missing compact output rule: %s", want)
		}
	}
}
