package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCleanDeletesRuntimeDirsOnly(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".codepatch.yml", "verify: []\n")
	writeTestFile(t, root, ".codepatch/ai-generated/a.patch", "patch\n")
	writeTestFile(t, root, ".codepatch/patches/a.patch", "patch\n")
	writeTestFile(t, root, ".codepatch/metrics/latest.json", "{}\n")
	writeTestFile(t, root, ".codepatch/sessions/session/ai-report.txt", "report\n")
	writeTestFile(t, root, ".codepatch/investigations/session/confirmed-files.txt", "file\n")
	writeTestFile(t, root, ".codepatch/keep/custom.txt", "keep\n")

	if err := runCLIInDir(root, "clean", "--yes"); err != nil {
		t.Fatal(err)
	}

	for _, dir := range runtimeArtifactDirs {
		if _, err := os.Stat(filepath.Join(root, ".codepatch", dir)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be deleted, err %v", dir, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".codepatch.yml")); err != nil {
		t.Fatalf("expected .codepatch.yml to remain: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".codepatch", "keep", "custom.txt")); err != nil {
		t.Fatalf("expected unrelated .codepatch content to remain: %v", err)
	}
}

func TestCleanKeepsCodepatchConfig(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".codepatch.yml", "verify: []\n")
	writeTestFile(t, root, ".codepatch/metrics/latest.json", "{}\n")

	if err := runCLIInDir(root, "clean", "--yes"); err != nil {
		t.Fatal(err)
	}

	if data, err := os.ReadFile(filepath.Join(root, ".codepatch.yml")); err != nil {
		t.Fatalf("expected .codepatch.yml to remain: %v", err)
	} else if string(data) != "verify: []\n" {
		t.Fatalf("unexpected .codepatch.yml content: %q", string(data))
	}
}
