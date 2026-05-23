package compress

import (
	"strings"
	"testing"
)

func TestPromptCompressionRemovesFillerAndKeepsMeaning(t *testing.T) {
	got := Prompt("Could you please help me identify the issue causing the deeplink handling to fail when encoded tokens are passed through the webview? Return only a valid unified git diff.", Medium)
	if strings.Contains(strings.ToLower(got), "could you") || strings.Contains(strings.ToLower(got), "please") {
		t.Fatalf("filler was not removed: %s", got)
	}
	if !strings.Contains(strings.ToLower(got), "deeplink") {
		t.Fatalf("technical meaning was lost: %s", got)
	}
	if !strings.Contains(strings.ToLower(got), "diff") {
		t.Fatalf("diff constraint was lost: %s", got)
	}
}
