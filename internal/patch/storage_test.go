package patch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStoreWritesPatchUnderRepoRootAIGenerated(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	stored, err := Store(root, []byte("diff --git a/a.txt b/a.txt\n"), now, "", NewMetadata(root, "feature/foo", now))
	if err != nil {
		t.Fatal(err)
	}
	wantPrefix := filepath.Join(root, ".codepatch", "ai-generated") + string(os.PathSeparator)
	if !strings.HasPrefix(stored, wantPrefix) {
		t.Fatalf("stored path = %q, want prefix %q", stored, wantPrefix)
	}
	if strings.Contains(stored, filepath.Join("nested", ".codepatch")) {
		t.Fatalf("stored path should not use nested .codepatch: %q", stored)
	}
	metadata, ok, err := ReadMetadata(stored)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected patch metadata")
	}
	if metadata.RepoRoot != root || metadata.RepoName != filepath.Base(root) || metadata.GitBranch != "feature/foo" {
		t.Fatalf("metadata = %+v", metadata)
	}
}

func TestStoreDoesNotDuplicateExistingAIGeneratedPatch(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, ".codepatch", "ai-generated", "20260523-120000-fix.patch")
	if err := os.MkdirAll(filepath.Dir(input), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("diff --git a/a.txt b/a.txt\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	stored, err := Store(root, []byte("diff --git a/a.txt b/a.txt\n"), now, input, NewMetadata(root, "main", now))
	if err != nil {
		t.Fatal(err)
	}
	if stored != input {
		t.Fatalf("stored path = %q, want existing input %q", stored, input)
	}
	matches, err := filepath.Glob(filepath.Join(root, ".codepatch", "ai-generated", "*.patch"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("patch artifacts = %d, want 1: %v", len(matches), matches)
	}
}
