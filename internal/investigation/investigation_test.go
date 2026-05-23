package investigation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/300Ech/codepatch/internal/config"
)

func TestExpandKeywordsIncludesAndroidCallTerms(t *testing.T) {
	keywords := ExpandKeywords("incoming call does not ring", "glyphMeetings", "quickcall", nil, config.Default().Investigation.KeywordGroups)
	got := strings.ToLower(strings.Join(keywords, "\n"))
	for _, want := range []string{"incoming", "call", "ring", "ringtone", "audiomanager", "notificationchannel", "quickcall"} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected keyword %q in:\n%s", want, got)
		}
	}
}

func TestBuildCreatesInvestigationArtifacts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "glyphMeetings/src/main/java/quickcall/QuickCallRingtoneManager.kt", `package quickcall

import android.media.AudioManager
import android.media.RingtoneManager

class QuickCallRingtoneManager {
    fun startRingtone() {}
    fun stopRingtone() {}
}
`)
	writeFile(t, root, "glyphMeetings/src/main/java/quickcall/IncomingCallService.kt", `package quickcall

class IncomingCallService {
    fun onIncomingCall() {}
}
`)
	result, err := Build(Options{
		Root:                   root,
		Bug:                    "incoming call does not ring",
		Module:                 "glyphMeetings",
		Feature:                "quickcall",
		WriteConfirmedTemplate: true,
		Config:                 config.Default(),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"investigation-prompt.txt", "candidate-files.txt", "ranked-files.txt", "flow-map.txt", "snippets.txt", "confirmed-files.txt"} {
		if _, err := os.Stat(filepath.Join(result.SessionDir, name)); err != nil {
			t.Fatalf("expected %s: %v", name, err)
		}
	}
	prompt, err := os.ReadFile(result.PromptPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prompt), "Investigate this bug") || !strings.Contains(string(prompt), "QuickCallRingtoneManager.kt") {
		t.Fatalf("unexpected prompt:\n%s", string(prompt))
	}
	confirmed, err := os.ReadFile(filepath.Join(result.SessionDir, "confirmed-files.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(confirmed), "QuickCallRingtoneManager.kt") {
		t.Fatalf("expected populated confirmed files:\n%s", string(confirmed))
	}
	aiGeneratedDir := filepath.Join(root, ".codepatch", "ai-generated")
	for _, name := range []string{"*-investigation.txt", "*-confirmed-files.txt"} {
		matches, err := filepath.Glob(filepath.Join(aiGeneratedDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) != 1 {
			t.Fatalf("expected one %s artifact under repo root, got %v", name, matches)
		}
	}
}

func writeFile(t *testing.T, root string, rel string, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
