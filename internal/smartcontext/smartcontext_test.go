package smartcontext

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/everts/codepatch/internal/config"
	contextpkg "github.com/everts/codepatch/internal/context"
)

func TestStripImports(t *testing.T) {
	got := StripImports("package a\n\nimport x.Y\nimport z.Q\n\nclass Foo")
	if strings.Contains(got, "import ") || strings.Contains(got, "package ") {
		t.Fatalf("imports/package not stripped:\n%s", got)
	}
	if !strings.Contains(got, "// imports omitted") {
		t.Fatalf("omission marker missing:\n%s", got)
	}
}

func TestApplyBudgetLimitsOutput(t *testing.T) {
	got := ApplyBudget([]string{strings.Repeat("a", 100), strings.Repeat("b", 1000)}, 40)
	if strings.Contains(got, strings.Repeat("b", 20)) {
		t.Fatalf("budget did not limit output")
	}
}

func TestCollapseUnchangedCode(t *testing.T) {
	got := CollapseUnchanged("class Foo {\n" + strings.Repeat("    val x = 1\n", 100) + "    fun relevant() {}\n}")
	if !strings.Contains(got, "omitted unrelated code") {
		t.Fatalf("expected collapsed output:\n%s", got)
	}
	if !strings.Contains(got, "fun relevant") {
		t.Fatalf("expected method signature to remain:\n%s", got)
	}
}

func TestErrorWindows(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Foo.kt")
	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, "line")
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := ErrorWindows(root, []ErrorLocation{{Path: "Foo.kt", Line: 50}}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || !strings.Contains(files[0].Path, "LINES: 45-55") {
		t.Fatalf("unexpected window: %#v", files)
	}
}

func TestRepoMapGeneration(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Foo.kt"), []byte("class Foo {\n fun load() {}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := RepoMap(root, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Foo.kt") || !strings.Contains(got, "class Foo") || !strings.Contains(got, "fun load()") {
		t.Fatalf("unexpected repo map:\n%s", got)
	}
}

func TestMinimalFiles(t *testing.T) {
	files := []contextpkg.File{{Path: "Foo.kt", Content: "package a\nimport x.Y\n\nclass Foo\n"}}
	got := MinimalFiles(files, true, true)
	if len(got) != 1 || strings.Contains(got[0].Content, "import ") {
		t.Fatalf("minimal context did not strip imports: %#v", got)
	}
}
