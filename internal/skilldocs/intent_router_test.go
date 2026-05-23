package skilldocs_test

import (
	"os"
	"strings"
	"testing"
)

func TestApplyIntentNeverExecutesCodepatchApply(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "- apply it")
	mustContain(t, doc, "- apply with codepatch")
	mustContain(t, doc, "do not apply")
	mustContain(t, doc, "never run `codepatch apply`")
	mustContain(t, doc, "do not execute the command")
	mustContain(t, doc, "run manually:")
	mustContain(t, doc, "codepatch apply .codepatch/ai-generated/<timestamp>-fix.patch")
}

func TestVerifyIntentNeverExecutesVerification(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "- run tests")
	mustContain(t, doc, "- run build")
	mustContain(t, doc, "- compile")
	mustContain(t, doc, "- run gradle")
	mustContain(t, doc, "do not run verification")
	mustContain(t, doc, "never run `codepatch verify`")
	mustContain(t, doc, "do not run gradle/build/test commands")
	mustContain(t, doc, "codepatch verify --ai-report")
}

func TestPatchIntentGeneratesPatchOnly(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "- fix it")
	mustContain(t, doc, "- generate patch")
	mustContain(t, doc, "generate patch artifact only")
	mustContain(t, doc, "do not apply")
	mustContain(t, doc, "do not verify")
	mustContain(t, doc, "output manual codepatch apply command")
}

func TestInvestigationWritesReportsOnly(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "write only .codepatch/ai-generated/ investigation artifacts")
	mustContain(t, doc, ".codepatch/ai-generated/<timestamp>-investigation.txt")
	mustContain(t, doc, ".codepatch/ai-generated/<timestamp>-confirmed-files.txt")
	mustContain(t, doc, "do not patch")
	mustContain(t, doc, "do not apply")
	mustContain(t, doc, "do not verify")
}

func TestNoSourceFilesEditedBySkill(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t) + "\n" + readSkillText(t))
	mustContain(t, doc, "never modify the working tree")
	mustContain(t, doc, "never edit source files directly")
	mustContain(t, doc, "never use editor apis to apply source changes")
	mustContain(t, doc, "forbidden writes:")
	mustContain(t, doc, "- source files")
}

func TestOnlyAiGeneratedArtifactsMayBeWritten(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t) + "\n" + readSkillText(t))
	mustContain(t, doc, "write only `.codepatch/ai-generated/` artifacts")
	mustContain(t, doc, "write only .codepatch/ai-generated/ investigation artifacts")
	mustContain(t, doc, "forbidden writes:")
	mustContain(t, doc, "- files outside `.codepatch/ai-generated/`")
}

func TestManualCommandIncludedForApplyAndVerify(t *testing.T) {
	doc := strings.ToLower(readIntentRouter(t))
	mustContain(t, doc, "run manually:")
	mustContain(t, doc, "codepatch apply .codepatch/ai-generated/<timestamp>-fix.patch")
	mustContain(t, doc, "codepatch verify --ai-report")
}

func TestSkillConfigIsPatchProducerOnly(t *testing.T) {
	doc := strings.ToLower(readSkillText(t))
	mustContain(t, doc, "mode: patch-producer-only")
	mustContain(t, doc, "auto_apply: false")
	mustContain(t, doc, "auto_verify: false")
	mustContain(t, doc, "allow_shell_apply: false")
	mustContain(t, doc, "allow_shell_verify: false")
	mustContain(t, doc, "allow_source_edits: false")
}

func TestPatchGenerationRulesForbidExecution(t *testing.T) {
	doc := strings.ToLower(readPatchGenerationRules(t))
	mustContain(t, doc, "do not run `git apply`")
	mustContain(t, doc, "do not run `codepatch apply`")
	mustContain(t, doc, "do not run `codepatch verify`")
	mustContain(t, doc, "do not run gradle/build/test/compile commands")
}

func readIntentRouter(t *testing.T) string {
	t.Helper()
	return readSkillDoc(t, "intent-router.txt")
}

func readSkillText(t *testing.T) string {
	t.Helper()
	return readSkillDoc(t, "skill.txt")
}

func readPatchGenerationRules(t *testing.T) string {
	t.Helper()
	return readSkillDoc(t, "patch-generation-rules.txt")
}

func readSkillDoc(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../codepatch-skill/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func mustContain(t *testing.T, doc string, want string) {
	t.Helper()
	if !strings.Contains(doc, want) {
		t.Fatalf("skill doc missing %q", want)
	}
}
