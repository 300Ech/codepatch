package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyAllowsDirtyCodepatchArtifacts(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, "app.txt", "one\n")
	runGit(t, root, "add", ".")
	runGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "initial")
	patchPath := createPatch(t, root, "app.txt", "two\n")
	writeTestFile(t, root, ".codepatch/ai-generated/20260523-120000-investigation.txt", "investigation\n")

	err := runCLIInDir(root, "apply", patchPath, "--no-branch", "--no-metrics-summary")
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "app.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "two\n" {
		t.Fatalf("app.txt = %q, want two", string(data))
	}
}

func TestApplyRefusesDirtySourceFiles(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, "app.txt", "one\n")
	writeTestFile(t, root, "other.txt", "clean\n")
	runGit(t, root, "add", ".")
	runGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "initial")
	patchPath := createPatch(t, root, "app.txt", "two\n")
	writeTestFile(t, root, "other.txt", "dirty\n")

	err := runCLIInDir(root, "apply", patchPath, "--no-branch", "--no-metrics-summary")
	if err == nil {
		t.Fatal("expected apply to refuse dirty source files")
	}
	if !strings.Contains(err.Error(), "uncommitted source changes") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestApplyDoesNotRunVerifyByDefault(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".codepatch.yml", "verify:\n  - sh -c 'echo verified > verified.txt'\n")
	writeTestFile(t, root, "app.txt", "one\n")
	runGit(t, root, "add", ".")
	runGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "initial")
	patchPath := createPatch(t, root, "app.txt", "two\n")

	err := runCLIInDir(root, "apply", patchPath, "--no-branch", "--no-metrics-summary")
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "verified.txt")); !os.IsNotExist(err) {
		t.Fatalf("apply ran verification unexpectedly, stat err=%v", err)
	}
}

func TestDirtyPathsFromPorcelain(t *testing.T) {
	got := dirtyPathsFromPorcelain("?? .codepatch/ai-generated/a.patch\n M app/src/Main.kt\nR  old.txt -> new.txt\n")
	want := []string{".codepatch/ai-generated/a.patch", "app/src/Main.kt", "old.txt", "new.txt"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("dirty paths = %v, want %v", got, want)
	}
}

func TestReadPatchInputResolvesCodepatchPathFromRepoRoot(t *testing.T) {
	root := t.TempDir()
	rootPatch := filepath.Join(root, ".codepatch", "ai-generated", "fix.patch")
	nestedPatch := filepath.Join(root, "nested", ".codepatch", "ai-generated", "fix.patch")
	if err := os.MkdirAll(filepath.Dir(rootPatch), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(nestedPatch), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rootPatch, []byte("root patch"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nestedPatch, []byte("nested patch"), 0o644); err != nil {
		t.Fatal(err)
	}
	old, _ := os.Getwd()
	if err := os.Chdir(filepath.Join(root, "nested")); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)

	data, err := readPatchInput(root, []string{".codepatch/ai-generated/fix.patch"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "root patch" {
		t.Fatalf("read %q, want root patch", string(data))
	}
	if got := patchInputPath(root, []string{".codepatch/ai-generated/fix.patch"}, false); got != rootPatch {
		t.Fatalf("patchInputPath = %q, want %q", got, rootPatch)
	}
}

func initGitRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit(t, root, "init")
	return root
}

func createPatch(t *testing.T, root string, rel string, newContent string) string {
	t.Helper()
	original, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, root, rel, newContent)
	out := runGitOutput(t, root, "diff", "--", rel)
	writeTestFile(t, root, rel, string(original))
	patchPath := filepath.Join(root, ".codepatch", "ai-generated", "20260523-120000-fix.patch")
	if err := os.MkdirAll(filepath.Dir(patchPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(patchPath, []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	return patchPath
}

func runCLIInDir(dir string, args ...string) error {
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		return err
	}
	defer os.Chdir(old)
	cmd := NewRootCommand()
	cmd.SetArgs(args)
	return cmd.Execute()
}

func writeTestFile(t *testing.T, root string, rel string, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func runGitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}

func runGitCheckIgnore(dir string, path string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "check-ignore", path).CombinedOutput()
	return string(out), err
}
