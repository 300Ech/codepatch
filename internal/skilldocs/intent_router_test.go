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

func readIntentRouter(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../codepatch-skill/intent-router.txt")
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
