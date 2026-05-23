package skilldocs_test

import (
	"os"
	"strings"
	"testing"
)

func TestApplyIntentExistingPatchRule(t *testing.T) {
	doc := readIntentRouter(t)
	mustContain(t, doc, "If latest patch exists: apply latest patch.")
}

func TestApplyIntentWithoutPatchUsesConfirmedFilesRule(t *testing.T) {
	doc := readIntentRouter(t)
	mustContain(t, doc, "If no patch exists but latest investigation/confirmed-files exists: generate patch from confirmed files, then apply.")
}

func TestApplyIntentWithoutContextAsksForContextRule(t *testing.T) {
	doc := readIntentRouter(t)
	mustContain(t, doc, "If neither patch nor investigation exists: ask for investigation or context.")
}

func TestPatchOnlyPhrasesDoNotGrantApplyPermission(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	for _, phrase := range []string{
		"- fix it",
		"- generate fix",
		"- create patch",
		"- implement fix",
		"- prepare patch",
		"- investigate",
		"- analyze",
	} {
		mustContain(t, doc, phrase)
	}
	mustContain(t, doc, "apply is not allowed for:")
	mustContain(t, doc, "\"fix it\" should generate a patch only. it must not apply.")
	mustContain(t, doc, "generate patch only")
	mustContain(t, doc, "do not apply")
}

func TestExplicitApplyPhrasesGrantApplyPermission(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	for _, phrase := range []string{
		"- apply it",
		"- apply the patch",
		"- apply with codepatch",
		"- run codepatch apply",
		"- generate and apply",
		"- fix and apply",
		"- patch and apply",
	} {
		mustContain(t, doc, phrase)
	}
	mustContain(t, doc, "apply_permission = true only when explicit apply wording is present.")
}

func TestInvestigationIntentNeverApplies(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "if investigation_intent:")
	mustContain(t, doc, "run investigation only")
	mustContain(t, doc, "do not apply")
	mustContain(t, doc, "- run codepatch apply")
}

func TestApplyPhraseMissingMeansNoCodepatchApply(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "never run `codepatch apply` unless the user explicitly asks to apply.")
	mustContain(t, doc, "generating a patch is not permission to apply it.")
	mustContain(t, doc, "apply_permission = true only when explicit apply wording is present.")
}

func TestSkillTextRequiresExplicitApply(t *testing.T) {
	doc := strings.ToLower(readSkillText(t))
	mustContain(t, doc, "never run `codepatch apply` unless the user explicitly asks to apply.")
	mustContain(t, doc, "generating a patch is not permission to apply it.")
	mustContain(t, doc, "if the user says \"fix it\", \"generate fix\", \"create patch\", \"implement fix\", or \"prepare patch\" without explicit apply wording:")
	mustContain(t, doc, "do not run `codepatch apply`.")
}

func readIntentRouter(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../codepatch-skill/intent-router.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readSkillText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../codepatch-skill/skill.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func mustContain(t *testing.T, doc string, want string) {
	t.Helper()
	if !strings.Contains(doc, want) {
		t.Fatalf("intent router missing %q", want)
	}
}
