package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUsesDefaultsWhenConfigMissing(t *testing.T) {
	cfg, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	def := Default()
	if cfg.MaxFileSizeKB != def.MaxFileSizeKB {
		t.Fatalf("MaxFileSizeKB = %d, want %d", cfg.MaxFileSizeKB, def.MaxFileSizeKB)
	}
	if cfg.MaxFiles != def.MaxFiles {
		t.Fatalf("MaxFiles = %d, want %d", cfg.MaxFiles, def.MaxFiles)
	}
	if cfg.MaxPatchSizeKB != def.MaxPatchSizeKB {
		t.Fatalf("MaxPatchSizeKB = %d, want %d", cfg.MaxPatchSizeKB, def.MaxPatchSizeKB)
	}
	if cfg.AIReport.MaxLogLines != def.AIReport.MaxLogLines {
		t.Fatalf("AIReport.MaxLogLines = %d, want %d", cfg.AIReport.MaxLogLines, def.AIReport.MaxLogLines)
	}
	if cfg.AIReport.MaxDiffLines != def.AIReport.MaxDiffLines {
		t.Fatalf("AIReport.MaxDiffLines = %d, want %d", cfg.AIReport.MaxDiffLines, def.AIReport.MaxDiffLines)
	}
	if !cfg.AIReport.IncludeFullDiff || !cfg.AIReport.IncludeChangedFiles || !cfg.AIReport.IncludeRawLogPath {
		t.Fatal("expected AI report boolean defaults to be enabled")
	}
	if cfg.ContextBudgetTokens != def.ContextBudgetTokens {
		t.Fatalf("ContextBudgetTokens = %d, want %d", cfg.ContextBudgetTokens, def.ContextBudgetTokens)
	}
	if cfg.MaxLinesAroundError != def.MaxLinesAroundError {
		t.Fatalf("MaxLinesAroundError = %d, want %d", cfg.MaxLinesAroundError, def.MaxLinesAroundError)
	}
	if cfg.Compression.Mode != "medium" {
		t.Fatalf("Compression.Mode = %q, want medium", cfg.Compression.Mode)
	}
	if !cfg.MinimalContext.StripImports || !cfg.MinimalContext.CollapseUnchangedCode || !cfg.MinimalContext.IncludeRepoMap {
		t.Fatal("expected minimal context defaults to be enabled")
	}
	if !cfg.RepoMap.Enabled || cfg.RepoMap.MaxSymbolsPerFile != 20 {
		t.Fatalf("unexpected repo map defaults: %#v", cfg.RepoMap)
	}
	if cfg.Investigation.MaxCandidateFiles != def.Investigation.MaxCandidateFiles {
		t.Fatalf("Investigation.MaxCandidateFiles = %d, want %d", cfg.Investigation.MaxCandidateFiles, def.Investigation.MaxCandidateFiles)
	}
	if cfg.Investigation.MaxFilesInPrompt != def.Investigation.MaxFilesInPrompt {
		t.Fatalf("Investigation.MaxFilesInPrompt = %d, want %d", cfg.Investigation.MaxFilesInPrompt, def.Investigation.MaxFilesInPrompt)
	}
	if cfg.Investigation.MaxSnippetsPerFile != def.Investigation.MaxSnippetsPerFile {
		t.Fatalf("Investigation.MaxSnippetsPerFile = %d, want %d", cfg.Investigation.MaxSnippetsPerFile, def.Investigation.MaxSnippetsPerFile)
	}
	if len(cfg.Investigation.KeywordGroups["android_call"]) == 0 {
		t.Fatal("expected default android_call investigation keywords")
	}
	if !cfg.Apply.AllowCodepatchDirty {
		t.Fatal("expected apply.allow_codepatch_dirty default enabled")
	}
	if cfg.Skill.Mode != "patch-producer-only" {
		t.Fatalf("Skill.Mode = %q, want patch-producer-only", cfg.Skill.Mode)
	}
	if cfg.Skill.AutoApply || cfg.Skill.AutoVerify || cfg.Skill.AllowShellApply || cfg.Skill.AllowShellVerify || cfg.Skill.AllowSourceEdits {
		t.Fatalf("expected skill automation defaults disabled: %#v", cfg.Skill)
	}
	if !cfg.Metrics.Enabled || !cfg.Metrics.PrintSummary || !cfg.Metrics.HistoryEnabled {
		t.Fatalf("expected metrics defaults enabled: %#v", cfg.Metrics)
	}
	if cfg.Metrics.TokenCharsRatio != 4 {
		t.Fatalf("Metrics.TokenCharsRatio = %f, want 4", cfg.Metrics.TokenCharsRatio)
	}
	if len(cfg.Ignore) != len(def.Ignore) {
		t.Fatalf("Ignore length = %d, want %d", len(cfg.Ignore), len(def.Ignore))
	}
}

func TestLoadAllowsSkillConfig(t *testing.T) {
	root := t.TempDir()
	data := []byte("skill:\n  mode: patch-producer-only\n  auto_apply: false\n  auto_verify: false\n  allow_shell_apply: false\n  allow_shell_verify: false\n  allow_source_edits: false\n")
	if err := os.WriteFile(filepath.Join(root, FileName), data, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Skill.Mode != "patch-producer-only" || cfg.Skill.AutoApply || cfg.Skill.AutoVerify || cfg.Skill.AllowShellApply || cfg.Skill.AllowShellVerify || cfg.Skill.AllowSourceEdits {
		t.Fatalf("expected skill config to load: %#v", cfg.Skill)
	}
}

func TestLoadAllowsDisablingCodepatchDirtyAllowance(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, FileName), []byte("apply:\n  allow_codepatch_dirty: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Apply.AllowCodepatchDirty {
		t.Fatal("expected apply.allow_codepatch_dirty=false to be preserved")
	}
}
