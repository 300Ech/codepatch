package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/300Ech/codepatch/internal/config"
)

type Input struct {
	Root          string
	Command       string
	ExitCode      int
	RawOutput     string
	Diff          string
	ChangedFiles  string
	OriginalPatch string
	Config        config.AIReport
	Now           time.Time
}

type Output struct {
	SessionDir        string
	OriginalPatchPath string
	RawLogPath        string
	SummaryPath       string
	DiffPath          string
	FilesChangedPath  string
	ReportPath        string
}

func Generate(input Input) (Output, error) {
	if input.Now.IsZero() {
		input.Now = time.Now()
	}
	sessionDir := filepath.Join(input.Root, ".codepatch", "sessions", input.Now.Format("20060102-150405"))
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return Output{}, err
	}

	filtered := filteredOutput(input.RawOutput, input.ExitCode, input.Config.MaxLogLines)
	diff := limitLines(input.Diff, input.Config.MaxDiffLines)
	summary := renderSummary(input.Command, input.ExitCode, filtered)

	out := Output{
		SessionDir:        sessionDir,
		OriginalPatchPath: filepath.Join(sessionDir, "original.patch"),
		RawLogPath:        filepath.Join(sessionDir, "verify.raw.log"),
		SummaryPath:       filepath.Join(sessionDir, "verify.summary.txt"),
		DiffPath:          filepath.Join(sessionDir, "applied.diff"),
		FilesChangedPath:  filepath.Join(sessionDir, "files-changed.txt"),
		ReportPath:        filepath.Join(sessionDir, "ai-report.txt"),
	}
	rawLogPath := ".codepatch/sessions/" + filepath.Base(sessionDir) + "/verify.raw.log"
	report := renderAIReport(input, filtered, diff, rawLogPath)

	if err := os.WriteFile(out.RawLogPath, []byte(input.RawOutput), 0o644); err != nil {
		return Output{}, err
	}
	if input.OriginalPatch != "" {
		if err := os.WriteFile(out.OriginalPatchPath, []byte(input.OriginalPatch), 0o644); err != nil {
			return Output{}, err
		}
	}
	if err := os.WriteFile(out.SummaryPath, []byte(summary), 0o644); err != nil {
		return Output{}, err
	}
	if err := os.WriteFile(out.DiffPath, []byte(input.Diff), 0o644); err != nil {
		return Output{}, err
	}
	if err := os.WriteFile(out.FilesChangedPath, []byte(input.ChangedFiles), 0o644); err != nil {
		return Output{}, err
	}
	if err := os.WriteFile(out.ReportPath, []byte(report), 0o644); err != nil {
		return Output{}, err
	}
	return out, nil
}

func Regenerate(root string, cfg config.AIReport) (Output, error) {
	sessionDir, err := LatestSession(root)
	if err != nil {
		return Output{}, err
	}
	raw, err := readSessionFile(sessionDir, "verify.raw.log")
	if err != nil {
		return Output{}, err
	}
	diff, err := readSessionFile(sessionDir, "applied.diff")
	if err != nil {
		return Output{}, err
	}
	changedFiles, _ := readSessionFile(sessionDir, "files-changed.txt")
	summary, _ := readSessionFile(sessionDir, "verify.summary.txt")
	command, exitCode := parseSummaryHeader(summary)
	if command == "" {
		command = "unknown"
	}

	filtered := filteredOutput(raw, exitCode, cfg.MaxLogLines)
	limitedDiff := limitLines(diff, cfg.MaxDiffLines)
	rawLogPath := ".codepatch/sessions/" + filepath.Base(sessionDir) + "/verify.raw.log"
	report := renderAIReport(Input{
		Root:         root,
		Command:      command,
		ExitCode:     exitCode,
		RawOutput:    raw,
		Diff:         diff,
		ChangedFiles: changedFiles,
		Config:       cfg,
	}, filtered, limitedDiff, rawLogPath)

	out := Output{
		SessionDir:        sessionDir,
		OriginalPatchPath: filepath.Join(sessionDir, "original.patch"),
		RawLogPath:        filepath.Join(sessionDir, "verify.raw.log"),
		SummaryPath:       filepath.Join(sessionDir, "verify.summary.txt"),
		DiffPath:          filepath.Join(sessionDir, "applied.diff"),
		FilesChangedPath:  filepath.Join(sessionDir, "files-changed.txt"),
		ReportPath:        filepath.Join(sessionDir, "ai-report.txt"),
	}
	if err := os.WriteFile(out.ReportPath, []byte(report), 0o644); err != nil {
		return Output{}, err
	}
	return out, nil
}

func LatestSession(root string) (string, error) {
	dir := filepath.Join(root, ".codepatch", "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	latest := ""
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if latest == "" || name > latest {
			latest = name
		}
	}
	if latest == "" {
		return "", fmt.Errorf("no codepatch sessions found")
	}
	return filepath.Join(dir, latest), nil
}

func renderSummary(command string, exitCode int, filtered FilterResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Failed command: %s\n", command)
	fmt.Fprintf(&b, "Exit code: %d\n\n", exitCode)
	b.WriteString("Relevant errors:\n")
	for _, line := range filtered.Lines {
		fmt.Fprintf(&b, "%s\n", line)
	}
	if filtered.Truncated {
		b.WriteString("\nSummary truncated by ai_report.max_log_lines.\n")
	}
	if len(filtered.Locations) > 0 {
		b.WriteString("\nRelevant locations:\n")
		for _, location := range filtered.Locations {
			fmt.Fprintf(&b, "%s\n", location)
		}
	}
	return b.String()
}

func filteredOutput(raw string, exitCode int, maxLines int) FilterResult {
	if exitCode == 0 {
		return FilterResult{
			Lines:     []string{"Verification succeeded. No failures were found."},
			Locations: []string{},
		}
	}
	return FilterLog(raw, maxLines)
}

func renderAIReport(input Input, filtered FilterResult, diff string, rawLogPath string) string {
	var b strings.Builder
	b.WriteString("You are fixing an existing source code repository.\n\n")
	b.WriteString("Return ONLY a valid unified git diff.\n")
	b.WriteString("Do not use markdown.\n")
	b.WriteString("Do not explain the changes.\n")
	b.WriteString("Do not wrap the diff in code fences.\n")
	b.WriteString("Use `diff --git a/path b/path` format.\n")
	b.WriteString("Only modify files needed to fix the verification failure.\n")
	b.WriteString("Preserve the existing code style.\n")
	b.WriteString("Include enough context in each hunk.\n")
	b.WriteString("If the fix cannot be done safely with the provided diff and errors, return an empty diff.\n\n")

	fmt.Fprintf(&b, "Failed command: %s\n", input.Command)
	fmt.Fprintf(&b, "Exit code: %d\n", input.ExitCode)
	if input.Config.IncludeRawLogPath {
		fmt.Fprintf(&b, "Raw log path: %s\n", rawLogPath)
	}
	b.WriteString("\nConcise error summary:\n")
	for _, line := range filtered.Lines {
		fmt.Fprintf(&b, "%s\n", line)
	}
	if filtered.Truncated {
		b.WriteString("Summary truncated by ai_report.max_log_lines.\n")
	}

	if len(filtered.Locations) > 0 {
		b.WriteString("\nRelevant file paths and line numbers:\n")
		for _, location := range filtered.Locations {
			fmt.Fprintf(&b, "%s\n", location)
		}
	}

	if input.Config.IncludeChangedFiles && strings.TrimSpace(input.ChangedFiles) != "" {
		b.WriteString("\nChanged files:\n")
		b.WriteString(strings.TrimRight(input.ChangedFiles, "\n"))
		b.WriteString("\n")
	}

	if input.Config.IncludeFullDiff {
		b.WriteString("\nCurrent applied diff:\n")
		if strings.TrimSpace(diff) == "" {
			b.WriteString("(No current git diff.)\n")
		} else {
			b.WriteString(diff)
			if !strings.HasSuffix(diff, "\n") {
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

func limitLines(text string, maxLines int) string {
	if maxLines <= 0 {
		return text
	}
	lines := strings.Split(text, "\n")
	if len(lines) <= maxLines {
		return text
	}
	return strings.Join(lines[:maxLines], "\n") + "\n... diff truncated by ai_report.max_diff_lines ...\n"
}

func readSessionFile(sessionDir, name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(sessionDir, name))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func parseSummaryHeader(summary string) (string, int) {
	var command string
	var exitCode int
	for _, line := range strings.Split(summary, "\n") {
		switch {
		case strings.HasPrefix(line, "Failed command: "):
			command = strings.TrimPrefix(line, "Failed command: ")
		case strings.HasPrefix(line, "Exit code: "):
			fmt.Sscanf(strings.TrimPrefix(line, "Exit code: "), "%d", &exitCode)
		}
	}
	return command, exitCode
}
