package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitCreatesGitignoreIfMissing(t *testing.T) {
	root := initGitRepo(t)

	if err := runCLIInDir(root, "init"); err != nil {
		t.Fatal(err)
	}

	data := readTestFile(t, root, ".gitignore")
	content := string(data)
	if !strings.Contains(content, ".codepatch/\n") {
		t.Fatalf("expected .codepatch/ ignore rule:\n%s", content)
	}
	if !strings.Contains(content, "!.codepatch.yml\n") {
		t.Fatalf("expected .codepatch.yml exception:\n%s", content)
	}
}

func TestInitAppendsCodepatchGitignoreIfMissing(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".gitignore", "build/\n")

	if err := runCLIInDir(root, "init"); err != nil {
		t.Fatal(err)
	}

	content := string(readTestFile(t, root, ".gitignore"))
	if !strings.Contains(content, "build/\n") {
		t.Fatalf("expected existing content to remain:\n%s", content)
	}
	if !strings.Contains(content, ".codepatch/\n") {
		t.Fatalf("expected .codepatch/ ignore rule:\n%s", content)
	}
}

func TestInitDoesNotDuplicateCodepatchGitignore(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".gitignore", ".codepatch/\n!.codepatch.yml\n")

	if err := runCLIInDir(root, "init"); err != nil {
		t.Fatal(err)
	}

	content := string(readTestFile(t, root, ".gitignore"))
	if got := strings.Count(content, ".codepatch/"); got != 1 {
		t.Fatalf("expected one .codepatch/ rule, got %d:\n%s", got, content)
	}
	if got := strings.Count(content, "!.codepatch.yml"); got != 1 {
		t.Fatalf("expected one .codepatch.yml exception, got %d:\n%s", got, content)
	}
}

func TestInitPreservesExistingGitignoreContent(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".gitignore", "# existing\nbuild/\n.DS_Store\n")

	if err := runCLIInDir(root, "init"); err != nil {
		t.Fatal(err)
	}

	content := string(readTestFile(t, root, ".gitignore"))
	for _, want := range []string{"# existing", "build/", ".DS_Store"} {
		if !strings.Contains(content, want) {
			t.Fatalf("expected %q to remain:\n%s", want, content)
		}
	}
}

func TestInitDoesNotIgnoreCodepatchConfig(t *testing.T) {
	root := initGitRepo(t)

	if err := runCLIInDir(root, "init"); err != nil {
		t.Fatal(err)
	}

	content := string(readTestFile(t, root, ".gitignore"))
	if !strings.Contains(content, "!.codepatch.yml") {
		t.Fatalf("expected .codepatch.yml exception:\n%s", content)
	}
	out, err := runGitCheckIgnore(root, ".codepatch.yml")
	if err == nil {
		t.Fatalf(".codepatch.yml should not be ignored, got %q", out)
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf(".codepatch.yml should not produce ignore output, got %q", out)
	}
}

func TestInitNoGitignoreSkipsGitignoreUpdate(t *testing.T) {
	root := initGitRepo(t)

	if err := runCLIInDir(root, "init", "--no-gitignore"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("expected no .gitignore, got err %v", err)
	}
}

func readTestFile(t *testing.T, root string, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return data
}
