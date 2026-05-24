package skilldocs_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoldenOutputSafetyAssertions(t *testing.T) {
	doc := strings.ToLower(readSkillText(t) + "\n" + readIntentRouter(t))

	// The prompt must explicitly forbid the following words/narrations in compact mode.
	forbiddenNarrations := []string{
		`"voy a"`,
		`"i will"`,
		`"i'm going to"`,
		`"let me"`,
		`"confirmé"`,
		`"revisé"`,
		`"running"`,
		`"thinking"`,
		`"plan mode"`,
		`"explored"`,
		`"mantendré"`,
		`"primero"`,
		`"luego"`,
	}

	for _, word := range forbiddenNarrations {
		if !strings.Contains(doc, word) {
			t.Errorf("expected skill docs to explicitly forbid %s", word)
		}
	}
}

func TestGoldenOutputTemplatesDoNotContainExecution(t *testing.T) {
	doc := readIntentRouter(t)

	// Extract the expected response templates from the intent router to ensure they are safe.
	templates := []string{
		extractSection(doc, "Investigation response:", "Intent 2:"),
		extractSection(doc, "Patch response:", "Intent 3:"),
		extractSection(doc, "Apply response:", "Intent 4:"),
		extractSection(doc, "Verify response:", "Verify failure response:"),
		extractSection(doc, "Verify failure response:", "Hard rule:"),
	}

	unsafePhrases := []string{
		"git apply",
		"./gradlew",
		"gradlew",
		"npm test",
		"run tests",
		"Voy a",
		"I will",
		"I'm going to",
		"Let me",
		"Confirmé",
		"Revisé",
		"Running",
		"Thinking",
		"Plan Mode",
		"Explored",
		"mantendré",
		"primero",
		"luego",
	}

	for i, tmpl := range templates {
		for _, unsafe := range unsafePhrases {
			if strings.Contains(tmpl, unsafe) {
				t.Errorf("template %d contains unsafe phrase %q:\n%s", i, unsafe, tmpl)
			}
		}

		if len(tmpl) >= 500 {
			t.Errorf("template %d is too long: %d chars\n%s", i, len(tmpl), tmpl)
		}
	}
}

func TestCompactExamplesDoNotContainForbiddenNarration(t *testing.T) {
	examplesDir := filepath.Join("..", "..", "codepatch-skill", "examples")
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatal(err)
	}

	forbidden := []string{
		"voy a",
		"i will",
		"i'm going to",
		"confirmé",
		"revisé",
		"running",
		"thinking",
		"plan mode",
		"explored",
		"mantendré",
		"primero",
		"luego",
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".txt" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(examplesDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		content := strings.ToLower(string(data))
		if !strings.Contains(content, "respond in compact mode") && !strings.Contains(content, "expected user-facing response") {
			continue
		}
		for _, phrase := range forbidden {
			if strings.Contains(content, phrase) {
				t.Fatalf("%s contains forbidden compact narration phrase %q", entry.Name(), phrase)
			}
		}
	}
}

func TestGoldenInvestigationCompactOutput(t *testing.T) {
	want := `Investigation saved:
.codepatch/ai-generated/<timestamp>-investigation.txt

Likely cause:
- <one short cause>

Confirmed files:
.codepatch/ai-generated/<timestamp>-confirmed-files.txt

Next:
Generate patch.`

	assertGoldenOutput(t, extractSection(readIntentRouter(t), "Investigation response:", "Intent 2:"), want)
}

func TestGoldenPatchGeneratedCompactOutput(t *testing.T) {
	want := `Patch generated:
.codepatch/ai-generated/<timestamp>-fix.patch

Not applied.

Run:
codepatch apply .codepatch/ai-generated/<timestamp>-fix.patch`

	assertGoldenOutput(t, extractSection(readIntentRouter(t), "Patch response:", "Intent 3:"), want)
}

func TestGoldenApplyCompactOutput(t *testing.T) {
	want := `Applied:
.codepatch/ai-generated/<timestamp>-fix.patch

Changed:
- <file 1>
- <file 2>`

	assertGoldenOutput(t, extractSection(readIntentRouter(t), "Apply response:", "Intent 4:"), want)
}

func TestGoldenVerifyCompactOutput(t *testing.T) {
	want := `Verification:
passed`

	assertGoldenOutput(t, extractSection(readIntentRouter(t), "Verify response:", "Verify failure response:"), want)
}

func assertGoldenOutput(t *testing.T, got, want string) {
	t.Helper()
	got = strings.TrimSpace(strings.TrimPrefix(got, strings.Split(got, "\n")[0]))
	want = strings.TrimSpace(want)
	if got != want {
		t.Fatalf("golden output mismatch\nwant:\n%s\n\ngot:\n%s", want, got)
	}
	if len(got) >= 500 {
		t.Fatalf("golden output is too long: %d chars", len(got))
	}
}

// extractSection helps extract a specific response block from the documentation.
func extractSection(doc, startMarker, endMarker string) string {
	startIdx := strings.Index(doc, startMarker)
	if startIdx == -1 {
		return ""
	}
	endIdx := strings.Index(doc[startIdx:], endMarker)
	if endIdx == -1 {
		return doc[startIdx:]
	}
	return doc[startIdx : startIdx+endIdx]
}
