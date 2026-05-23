package context

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderIncludesFiles(t *testing.T) {
	var out bytes.Buffer
	files := []File{
		{Path: "app/src/main/java/Foo.kt", Content: "class Foo\n"},
		{Path: "app/src/main/java/Bar.kt", Content: "class Bar"},
	}

	if err := Render(&out, "/repo", files); err != nil {
		t.Fatalf("render failed: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"Repository root: /repo",
		"FILE: app/src/main/java/Foo.kt",
		"----- BEGIN FILE -----\nclass Foo\n----- END FILE -----",
		"FILE: app/src/main/java/Bar.kt",
		"----- BEGIN FILE -----\nclass Bar\n----- END FILE -----",
		"Return ONLY a valid unified git diff.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("rendered context missing %q\n%s", want, got)
		}
	}
}
