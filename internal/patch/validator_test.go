package patch

import "testing"

func TestValidateRejectsMarkdown(t *testing.T) {
	err := Validate([]byte("```diff\ndiff --git a/foo.txt b/foo.txt\n```"), ValidationOptions{})
	if err == nil {
		t.Fatal("expected markdown fence to be rejected")
	}
}

func TestValidateRejectsAbsolutePaths(t *testing.T) {
	data := []byte("diff --git a/foo.txt b//tmp/foo.txt\n")
	err := Validate(data, ValidationOptions{})
	if err == nil {
		t.Fatal("expected absolute path to be rejected")
	}
}

func TestValidateRejectsParentDirectoryPaths(t *testing.T) {
	data := []byte("diff --git a/foo.txt b/../foo.txt\n")
	err := Validate(data, ValidationOptions{})
	if err == nil {
		t.Fatal("expected parent directory path to be rejected")
	}
}

func TestValidateAllowsEmptyDiff(t *testing.T) {
	if err := Validate([]byte(" \n\t\n"), ValidationOptions{}); err != nil {
		t.Fatalf("expected empty diff to be valid: %v", err)
	}
}
