package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyAIReportDoesNotPrintRawLog(t *testing.T) {
	root := initGitRepo(t)
	writeTestFile(t, root, ".codepatch.yml", "verify:\n  - sh -c 'echo RAW_LOG_SHOULD_NOT_PRINT && exit 1'\n")
	runGit(t, root, "add", ".")
	runGit(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "initial")

	out, err := runCLIInDirWithOutput(root, "verify", "--ai-report", "--no-metrics-summary")
	if err == nil {
		t.Fatal("expected verify to fail")
	}
	if !strings.Contains(out, "Verification:\nfailed") {
		t.Fatalf("expected compact failure output, got:\n%s", out)
	}
	if !strings.Contains(out, "AI report:\n.codepatch/sessions/") {
		t.Fatalf("expected AI report path, got:\n%s", out)
	}
	if strings.Contains(out, "RAW_LOG_SHOULD_NOT_PRINT") {
		t.Fatalf("verify printed raw log:\n%s", out)
	}
	matches, err := filepath.Glob(filepath.Join(root, ".codepatch", "sessions", "*", "ai-report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected one AI report, got %v", matches)
	}
}

func runCLIInDirWithOutput(dir string, args ...string) (string, error) {
	oldWd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		return "", err
	}
	defer os.Chdir(oldWd)

	oldStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = writer

	cmd := NewRootCommand()
	cmd.SetArgs(args)
	execErr := cmd.Execute()

	_ = writer.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, reader)
	_ = reader.Close()
	return buf.String(), execErr
}
