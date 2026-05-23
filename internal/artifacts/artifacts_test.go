package artifacts

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLatestPatchChoosesMostRecentAIGeneratedPatch(t *testing.T) {
	root := t.TempDir()
	dir := AIGeneratedDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldPath := filepath.Join(dir, "20260523-100000-old.patch")
	newPath := filepath.Join(dir, "20260523-110000-new.patch")
	writeArtifact(t, oldPath)
	writeArtifact(t, newPath)
	oldTime := time.Date(2026, 5, 23, 10, 0, 0, 0, time.UTC)
	newTime := time.Date(2026, 5, 23, 11, 0, 0, 0, time.UTC)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newPath, newTime, newTime); err != nil {
		t.Fatal(err)
	}

	got, ok, err := LatestPatch(root)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got != newPath {
		t.Fatalf("LatestPatch = %q, %v; want %q, true", got, ok, newPath)
	}
}

func TestLatestConfirmedFilesChoosesMostRecentAIGeneratedFile(t *testing.T) {
	root := t.TempDir()
	dir := AIGeneratedDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldPath := filepath.Join(dir, "20260523-100000-confirmed-files.txt")
	newPath := filepath.Join(dir, "20260523-110000-confirmed-files.txt")
	writeArtifact(t, oldPath)
	writeArtifact(t, newPath)
	oldTime := time.Date(2026, 5, 23, 10, 0, 0, 0, time.UTC)
	newTime := time.Date(2026, 5, 23, 11, 0, 0, 0, time.UTC)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newPath, newTime, newTime); err != nil {
		t.Fatal(err)
	}

	got, ok, err := LatestConfirmedFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got != newPath {
		t.Fatalf("LatestConfirmedFiles = %q, %v; want %q, true", got, ok, newPath)
	}
}

func TestOnlyCodepatchPaths(t *testing.T) {
	if !OnlyCodepatchPaths([]string{".codepatch/ai-generated/a.patch", ".codepatch/metrics/latest.json"}) {
		t.Fatal("expected .codepatch-only paths to pass")
	}
	if OnlyCodepatchPaths([]string{".codepatch/ai-generated/a.patch", "app/src/Main.kt"}) {
		t.Fatal("expected source paths to fail")
	}
}

func writeArtifact(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}
