package metrics

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/300Ech/codepatch/internal/config"
)

func TestEstimateTokens(t *testing.T) {
	if got := EstimateTokens(9, 4); got != 3 {
		t.Fatalf("EstimateTokens = %d, want 3", got)
	}
}

func TestSaveWritesLatestAndHistory(t *testing.T) {
	root := t.TempDir()
	cfg := config.Default()
	record := NewRecord("context", 4)
	record.OutputChars = 40
	Finalize(&record, 4)
	if _, err := Save(root, cfg, record); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".codepatch", "metrics", "latest.json")); err != nil {
		t.Fatal(err)
	}
	history, err := os.ReadFile(filepath.Join(root, ".codepatch", "metrics", "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(strings.TrimSpace(string(history)), "\n") + 1; lines != 1 {
		t.Fatalf("history lines = %d, want 1", lines)
	}
}

func TestReductionPercent(t *testing.T) {
	if got := ReductionPercent(100, 25); got != 75 {
		t.Fatalf("ReductionPercent = %f, want 75", got)
	}
}

func TestDisabledMetricsDoesNotWrite(t *testing.T) {
	root := t.TempDir()
	cfg := config.Default()
	cfg.Metrics.Enabled = false
	if err := RecordAndMaybePrint(root, cfg, NewRecord("context", 4), true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".codepatch", "metrics")); !os.IsNotExist(err) {
		t.Fatalf("metrics directory should not exist")
	}
}

func TestFormatSummary(t *testing.T) {
	record := NewRecord("compress-prompt", 4)
	record.InputChars = 100
	record.OutputChars = 25
	record.ReductionPercent = ReductionPercent(100, 25)
	Finalize(&record, 4)
	got := FormatSummary(record)
	if !strings.Contains(got, "Metrics:") || !strings.Contains(got, "reduction") {
		t.Fatalf("unexpected summary:\n%s", got)
	}
}

func TestComparisonCalculation(t *testing.T) {
	c := NewComparison("task", "cursor", 48000, 17000, 12000, 3500)
	if c.TokensSaved != 49500 {
		t.Fatalf("TokensSaved = %d, want 49500", c.TokensSaved)
	}
	if c.SavingsPercent < 76 || c.SavingsPercent > 77 {
		t.Fatalf("SavingsPercent = %f, want about 76", c.SavingsPercent)
	}
}
